package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"
)

type slugItem struct {
	Slug          string   `json:"slug"`
	ID            int64    `json:"id"`
	OverallScore  *float64 `json:"overall_score,omitempty"`
	TacticalScore *float64 `json:"tactical_score,omitempty"`
	EDCScore      *float64 `json:"edc_score,omitempty"`
	ValueScore    *float64 `json:"value_score,omitempty"`
	ThrowScore    *float64 `json:"throw_score,omitempty"`
	FloodScore    *float64 `json:"flood_score,omitempty"`
}

type flashlightFilters struct {
	BatteryType string
	UseCase     string
	MinPrice    *float64
	MaxPrice    *float64
	MinLumens   *int64
	MaxLumens   *int64
	MinThrow    *int64
	MaxThrow    *int64
	IPRating    string
	Brand       string
	Query       string
	SortBy      string
	Order       string
	Page        int
	PageSize    int
}

func availabilityStatus(inStock sql.NullBool) string {
	if !inStock.Valid {
		return "unknown"
	}
	if inStock.Bool {
		return "in_stock"
	}
	return "out_of_stock"
}

func (s *Server) listFlashlights(ctx context.Context, f flashlightFilters) ([]flashlightItem, int, error) {
	where, args := buildFlashlightWhere(f)

	// FLR-QA-01 follow-up #2: Apply lumen filter to category list (use_case filter) the same as rankings
	// Exclude max_lumens < 100 UNLESS requested use_case is specialty (penlight, keychain, toy)
	lumenFilter := ""
	if f.UseCase != "" && f.UseCase != "penlight" && f.UseCase != "keychain" && f.UseCase != "toy" {
		lumenFilter = `
	  AND (s.max_lumens IS NULL OR s.max_lumens >= 100)`
	}

	sortExpr := sortColumn(f.SortBy)
	order := "DESC"
	if strings.EqualFold(f.Order, "asc") {
		order = "ASC"
	}
	offset := (f.Page - 1) * f.PageSize

	// FLR-QA-01 follow-up #1: Over-fetch to allow for filtering OOS without alternates
	fetchLimit := f.PageSize * 3

	query := fmt.Sprintf(`
WITH latest_run AS (
	SELECT id
	FROM scoring_runs
	WHERE status = 'completed'
	ORDER BY completed_at DESC NULLS LAST, id DESC
	LIMIT 1
),
latest_price AS (
	SELECT DISTINCT ON (p.flashlight_id)
		p.flashlight_id,
		p.price,
		p.in_stock,
		p.captured_at
	FROM flashlight_price_snapshots p
	WHERE p.currency_code = 'USD'
	ORDER BY p.flashlight_id, p.captured_at DESC, p.id DESC
),
latest_affiliate AS (
	SELECT DISTINCT ON (a.flashlight_id)
		a.flashlight_id,
		a.affiliate_url
	FROM affiliate_links a
	WHERE a.provider = 'amazon'
	  AND a.region_code = 'US'
	  AND a.is_active = TRUE
	ORDER BY a.flashlight_id, a.is_primary DESC, a.updated_at DESC, a.id DESC
),
latest_media AS (
	SELECT DISTINCT ON (m.flashlight_id)
		m.flashlight_id,
		m.url
	FROM flashlight_media m
	WHERE m.media_type = 'image'
	ORDER BY m.flashlight_id, m.sort_order ASC, m.id ASC
),
latest_scores AS (
	SELECT
		fs.flashlight_id,
		MAX(CASE WHEN sp.slug = 'overall' THEN fs.score END) AS overall_score,
		MAX(CASE WHEN sp.slug = 'tactical' THEN fs.score END) AS tactical_score,
		MAX(CASE WHEN sp.slug = 'edc' THEN fs.score END) AS edc_score,
		MAX(CASE WHEN sp.slug = 'value' THEN fs.score END) AS value_score,
		MAX(CASE WHEN sp.slug = 'throw' THEN fs.score END) AS throw_score,
		MAX(CASE WHEN sp.slug = 'flood' THEN fs.score END) AS flood_score
	FROM flashlight_scores fs
	JOIN scoring_profiles sp ON sp.id = fs.profile_id
	JOIN latest_run lr ON lr.id = fs.run_id
	GROUP BY fs.flashlight_id
),
battery_agg AS (
	SELECT
		fbc.flashlight_id,
		json_agg(bt.code ORDER BY bt.code) AS battery_types
	FROM flashlight_battery_compatibility fbc
	JOIN battery_types bt ON bt.id = fbc.battery_type_id
	GROUP BY fbc.flashlight_id
),
use_case_agg AS (
	SELECT
		fuc.flashlight_id,
		json_agg(u.slug ORDER BY u.slug) AS use_case_tags
	FROM flashlight_use_cases fuc
	JOIN use_cases u ON u.id = fuc.use_case_id
	GROUP BY fuc.flashlight_id
)
SELECT
	f.id,
	b.name,
	f.name,
	f.slug,
	f.model_code,
	f.description,
	lm.url,
	la.affiliate_url,
	s.max_lumens,
	s.max_candela,
	s.beam_distance_m,
	s.runtime_high_min,
	s.waterproof_rating,
	s.weight_g,
	s.switch_type,
	s.led_model,
	lp.price,
	lp.in_stock,
	lp.captured_at,
	ls.overall_score,
	ls.tactical_score,
	ls.edc_score,
	ls.value_score,
	ls.throw_score,
	ls.flood_score,
	COALESCE(ba.battery_types, '[]'::json),
	COALESCE(uca.use_case_tags, '[]'::json)
FROM flashlights f
JOIN brands b ON b.id = f.brand_id
LEFT JOIN flashlight_specs s ON s.flashlight_id = f.id
LEFT JOIN latest_price lp ON lp.flashlight_id = f.id
LEFT JOIN latest_affiliate la ON la.flashlight_id = f.id
LEFT JOIN latest_media lm ON lm.flashlight_id = f.id
LEFT JOIN latest_scores ls ON ls.flashlight_id = f.id
LEFT JOIN battery_agg ba ON ba.flashlight_id = f.id
LEFT JOIN use_case_agg uca ON uca.flashlight_id = f.id
%s%s
  AND lp.in_stock = TRUE
  AND la.affiliate_url IS NOT NULL
  AND la.affiliate_url != ''
ORDER BY 
	%s %s,
	f.id ASC
LIMIT %d OFFSET %d
`, where, lumenFilter, sortExpr, order, fetchLimit, offset)

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	// FLR-QA-01 follow-up: Over-fetch candidates to filter OOS without alternates
	type itemWithScore struct {
		item         flashlightItem
		overallScore float64
	}
	candidates := make([]itemWithScore, 0, fetchLimit)
	
	for rows.Next() {
		var (
			item                                               flashlightItem
			maxLumens, maxCandela, beam, runtimeHi             sql.NullInt64
			modelCode, description, imageURL                   sql.NullString
			ip, amazonURL, switchType, ledModel                sql.NullString
			weight                                             sql.NullFloat64
			price, overall, tactical, edc, value, throw, flood sql.NullFloat64
			priceUpdatedAt                                     sql.NullTime
			amazonInStock                                      sql.NullBool
			batteryTypesJSON, useCaseTagsJSON                  []byte
		)
		if err := rows.Scan(
			&item.ID,
			&item.Brand,
			&item.Name,
			&item.Slug,
			&modelCode,
			&description,
			&imageURL,
			&amazonURL,
			&maxLumens,
			&maxCandela,
			&beam,
			&runtimeHi,
			&ip,
			&weight,
			&switchType,
			&ledModel,
			&price,
			&amazonInStock,
			&priceUpdatedAt,
			&overall,
			&tactical,
			&edc,
			&value,
			&throw,
			&flood,
			&batteryTypesJSON,
			&useCaseTagsJSON,
		); err != nil {
			return nil, 0, err
		}
		item.ModelCode = nullString(modelCode)
		item.Description = nullString(description)
		item.ImageURL = nullString(imageURL)
		item.AmazonURL = nullString(amazonURL)
		item.MaxLumens = nullInt(maxLumens)
		item.MaxCandela = nullInt(maxCandela)
		item.BeamDistanceM = nullInt(beam)
		item.RuntimeHighMin = nullInt(runtimeHi)
		item.Waterproof = nullString(ip)
		item.WeightG = nullFloat(weight)
		item.SwitchType = nullString(switchType)
		item.LEDModel = nullString(ledModel)
		item.PriceUSD = nullFloat(price)
		item.PriceLastUpdatedAt = nullTimeString(priceUpdatedAt)
		item.InStock = nullBool(amazonInStock)
		item.AvailabilityStatus = availabilityStatus(amazonInStock)
		item.OverallScore = nullFloat(overall)
		item.TacticalScore = nullFloat(tactical)
		item.EDCScore = nullFloat(edc)
		item.ValueScore = nullFloat(value)
		item.ThrowScore = nullFloat(throw)
		item.FloodScore = nullFloat(flood)
		item.BatteryTypes = decodeJSONStringArray(batteryTypesJSON)
		item.UseCaseTags = decodeJSONStringArray(useCaseTagsJSON)
		
		overallScore := 0.0
		if overall.Valid {
			overallScore = overall.Float64
		}
		candidates = append(candidates, itemWithScore{item: item, overallScore: overallScore})
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	total, err := s.countFlashlights(ctx, where, args)
	if err != nil {
		return nil, 0, err
	}

	// FLR-QA-01 follow-up #1: Attach alternates and filter out OOS without alternates
	// Use the requested use_case for the alt ladder (not hardcoded "overall")
	useCase := f.UseCase
	if useCase == "" {
		useCase = "overall"
	}
	
	items := make([]flashlightItem, 0, f.PageSize)
	for _, iws := range candidates {
		if len(items) >= f.PageSize {
			break
		}
		
		item := iws.item
		// Filter out products without valid purchase CTAs (out of stock OR missing affiliate URL)
		// Shopping/discovery listings show only currently purchasable products
		hasValidAffiliateURL := item.AmazonURL != nil && *item.AmazonURL != ""
		isCurrentlyPurchasable := item.AvailabilityStatus == "in_stock" && hasValidAffiliateURL
		
		if isCurrentlyPurchasable {
			items = append(items, item)
		}
		// Out-of-stock products excluded from shopping listings
		// Detail pages remain accessible via direct URLs
	}

	return items, total, nil
}

func (s *Server) countFlashlights(ctx context.Context, where string, args []any) (int, error) {
	query := fmt.Sprintf(`
SELECT COUNT(*)
FROM flashlights f
JOIN brands b ON b.id = f.brand_id
LEFT JOIN flashlight_specs s ON s.flashlight_id = f.id
LEFT JOIN (
	SELECT DISTINCT ON (p.flashlight_id)
		p.flashlight_id,
		p.price,
		p.in_stock
	FROM flashlight_price_snapshots p
	WHERE p.currency_code = 'USD'
	ORDER BY p.flashlight_id, p.captured_at DESC
) lp ON lp.flashlight_id = f.id
LEFT JOIN (
	SELECT DISTINCT ON (al.flashlight_id)
		al.flashlight_id,
		al.affiliate_url
	FROM affiliate_links al
	WHERE al.provider = 'amazon'
	  AND al.region_code = 'US'
	  AND al.is_active = TRUE
	ORDER BY al.flashlight_id, al.is_primary DESC, al.updated_at DESC
) la ON la.flashlight_id = f.id
%s
  AND lp.in_stock = TRUE
  AND la.affiliate_url IS NOT NULL
  AND la.affiliate_url != ''
`, where)
	var total int
	if err := s.db.QueryRowContext(ctx, query, args...).Scan(&total); err != nil {
		return 0, err
	}
	return total, nil
}

func (s *Server) getFlashlightByID(ctx context.Context, id int64) (flashlightDetail, error) {
	query := `
WITH latest_run AS (
	SELECT id
	FROM scoring_runs
	WHERE status = 'completed'
	ORDER BY completed_at DESC NULLS LAST, id DESC
	LIMIT 1
),
latest_price AS (
	SELECT p.price, p.in_stock, p.captured_at
	FROM flashlight_price_snapshots p
	WHERE p.flashlight_id = $1
	  AND p.currency_code = 'USD'
	ORDER BY p.captured_at DESC, p.id DESC
	LIMIT 1
),
latest_amazon AS (
	SELECT aps.rating_count, aps.average_rating, aps.captured_at
	FROM amazon_product_snapshots aps
	WHERE aps.flashlight_id = $1
	ORDER BY aps.captured_at DESC
	LIMIT 1
),
latest_affiliate AS (
	SELECT a.affiliate_url, a.asin
	FROM affiliate_links a
	WHERE a.flashlight_id = $1
	  AND a.provider = 'amazon'
	  AND a.region_code = 'US'
	  AND a.is_active = TRUE
	ORDER BY a.is_primary DESC, a.updated_at DESC, a.id DESC
	LIMIT 1
),
latest_scores AS (
	SELECT
		MAX(CASE WHEN sp.slug = 'overall' THEN fs.score END) AS overall_score,
		MAX(CASE WHEN sp.slug = 'tactical' THEN fs.score END) AS tactical_score,
		MAX(CASE WHEN sp.slug = 'edc' THEN fs.score END) AS edc_score,
		MAX(CASE WHEN sp.slug = 'value' THEN fs.score END) AS value_score,
		MAX(CASE WHEN sp.slug = 'throw' THEN fs.score END) AS throw_score,
		MAX(CASE WHEN sp.slug = 'flood' THEN fs.score END) AS flood_score,
		-- Breakdown JSON is identical across profiles for a given run.
		(
			SELECT fs2.metric_breakdown
			FROM flashlight_scores fs2
			JOIN scoring_profiles sp2 ON sp2.id = fs2.profile_id
			WHERE fs2.run_id = (SELECT id FROM latest_run)
			  AND fs2.flashlight_id = $1
			  AND sp2.slug = 'overall'
			LIMIT 1
		) AS metric_breakdown
	FROM flashlight_scores fs
	JOIN scoring_profiles sp ON sp.id = fs.profile_id
	JOIN latest_run lr ON lr.id = fs.run_id
	WHERE fs.flashlight_id = $1
)
SELECT
	f.id,
	b.name,
	f.name,
	f.slug,
	f.model_code,
	b.slug,
	b.website_url,
	b.country_code,
	EXTRACT(YEAR FROM f.launch_date)::INTEGER,
	f.msrp_usd,
	f.manufacturer_url,
	f.description,
	(
		SELECT m.url
		FROM flashlight_media m
		WHERE m.flashlight_id = f.id
		  AND m.media_type = 'image'
		ORDER BY m.sort_order ASC, m.id ASC
		LIMIT 1
	) AS image_url,
	(SELECT affiliate_url FROM latest_affiliate),
	(SELECT asin FROM latest_affiliate),
	s.max_lumens,
	s.sustained_lumens,
	s.max_candela,
	s.beam_distance_m,
	s.runtime_low_min,
	s.runtime_medium_min,
	s.runtime_high_min,
	s.runtime_turbo_min,
	s.runtime_500_min,
	s.turbo_stepdown_sec,
	s.beam_pattern,
	s.recharge_type,
	s.battery_replaceable,
	s.waterproof_rating,
	s.weight_g,
	s.length_mm,
	s.head_diameter_mm,
	s.body_diameter_mm,
	s.impact_resistance_m,
	s.body_material,
	s.usb_c_rechargeable,
	s.battery_included,
	s.battery_rechargeable,
	s.has_strobe,
	s.has_memory_mode,
	s.has_lockout,
	s.has_moonlight_mode,
	s.has_magnetic_tailcap,
	s.has_pocket_clip,
	s.switch_type,
	s.led_model,
	s.cri,
	s.cct_min_k,
	s.cct_max_k,
	(SELECT price FROM latest_price),
	(SELECT in_stock FROM latest_price),
	(SELECT captured_at FROM latest_price),
	(SELECT rating_count FROM latest_amazon),
	(SELECT average_rating FROM latest_amazon),
	(SELECT captured_at FROM latest_amazon),
	(SELECT overall_score FROM latest_scores),
	(SELECT tactical_score FROM latest_scores),
	(SELECT edc_score FROM latest_scores),
	(SELECT value_score FROM latest_scores),
	(SELECT throw_score FROM latest_scores),
	(SELECT flood_score FROM latest_scores),
	(SELECT metric_breakdown FROM latest_scores),
	COALESCE(
		(
			SELECT json_agg(bt.code ORDER BY bt.code)
			FROM flashlight_battery_compatibility fbc
			JOIN battery_types bt ON bt.id = fbc.battery_type_id
			WHERE fbc.flashlight_id = f.id
		),
		'[]'::json
	) AS battery_types,
	COALESCE(
		(
			SELECT json_agg(m.url ORDER BY m.sort_order, m.id)
			FROM flashlight_media m
			WHERE m.flashlight_id = f.id
			  AND m.media_type = 'image'
		),
		'[]'::json
	) AS image_urls,
	COALESCE(
		(
			SELECT json_agg(
				json_build_object(
					'name', fm.mode_name,
					'output_lumens', fm.output_lumens,
					'runtime_min', fm.runtime_min,
					'candela', fm.candela,
					'beam_distance_m', fm.beam_distance_m
				)
				ORDER BY fm.mode_order ASC, fm.id ASC
			)
			FROM flashlight_modes fm
			WHERE fm.flashlight_id = f.id
		),
		'[]'::json
	) AS modes,
	COALESCE(
		(
			SELECT json_agg(u.slug ORDER BY u.slug)
			FROM flashlight_use_cases fuc
			JOIN use_cases u ON u.id = fuc.use_case_id
			WHERE fuc.flashlight_id = f.id
		),
		'[]'::json
	) AS use_case_tags
FROM flashlights f
JOIN brands b ON b.id = f.brand_id
LEFT JOIN flashlight_specs s ON s.flashlight_id = f.id
WHERE f.id = $1
`

	var (
		item                                                                                                                                                        flashlightDetail
		modelCode, desc, imageURL, ip, amazonURL, asin, switchType, ledModel, beamPattern, rechargeType, bodyMaterial, brandSlug, brandWebsiteURL, brandCountryCode, manufacturerURL sql.NullString
		releaseYear, maxLumens, sustainedLumens, maxCandela, beam, runtimeLow, runtimeMedium, runtimeHi, runtimeTurbo, runtime500, turboStepdown, cri               sql.NullInt64
		cctMinK, cctMaxK                                                                                                                                            sql.NullInt64
		msrpUSD, weight, lengthMM, headMM, bodyMM, impact, price, amazonAvgRating, overall, tactical, edc, value, throw, flood                                      sql.NullFloat64
		batteryReplaceable, usbC, batteryIncluded, batteryRechargeable, amazonInStock                                                                               sql.NullBool
		hasStrobe, hasMemoryMode, hasLockout, hasMoonlight, hasMagTailcap, hasPocketClip                                                                            sql.NullBool
		priceUpdatedAt, amazonSyncedAt                                                                                                                              sql.NullTime
		amazonRatingCount                                                                                                                                           sql.NullInt64
		batteryTypesJSON, imageURLsJSON, modesJSON, useCaseTagsJSON, metricBreakdownJSON                                                                            []byte
	)

	if err := s.db.QueryRowContext(ctx, query, id).Scan(
		&item.ID,
		&item.Brand,
		&item.Name,
		&item.Slug,
		&modelCode,
		&brandSlug,
		&brandWebsiteURL,
		&brandCountryCode,
		&releaseYear,
		&msrpUSD,
		&manufacturerURL,
		&desc,
		&imageURL,
		&amazonURL,
		&asin,
		&maxLumens,
		&sustainedLumens,
		&maxCandela,
		&beam,
		&runtimeLow,
		&runtimeMedium,
		&runtimeHi,
		&runtimeTurbo,
		&runtime500,
		&turboStepdown,
		&beamPattern,
		&rechargeType,
		&batteryReplaceable,
		&ip,
		&weight,
		&lengthMM,
		&headMM,
		&bodyMM,
		&impact,
		&bodyMaterial,
		&usbC,
		&batteryIncluded,
		&batteryRechargeable,
		&hasStrobe,
		&hasMemoryMode,
		&hasLockout,
		&hasMoonlight,
		&hasMagTailcap,
		&hasPocketClip,
		&switchType,
		&ledModel,
		&cri,
		&cctMinK,
		&cctMaxK,
		&price,
		&amazonInStock,
		&priceUpdatedAt,
		&amazonRatingCount,
		&amazonAvgRating,
		&amazonSyncedAt,
		&overall,
		&tactical,
		&edc,
		&value,
		&throw,
		&flood,
		&metricBreakdownJSON,
		&batteryTypesJSON,
		&imageURLsJSON,
		&modesJSON,
		&useCaseTagsJSON,
	); err != nil {
		return flashlightDetail{}, err
	}

	item.ModelCode = nullString(modelCode)
	item.BrandSlug = nullString(brandSlug)
	item.BrandWebsiteURL = nullString(brandWebsiteURL)
	item.BrandCountryCode = nullString(brandCountryCode)
	item.ManufacturerURL = nullString(manufacturerURL)
	item.ReleaseYear = nullInt(releaseYear)
	item.MSRPUSD = nullFloat(msrpUSD)
	item.Description = nullString(desc)
	item.ImageURL = nullString(imageURL)
	item.AmazonURL = nullString(amazonURL)
	item.ASIN = nullString(asin)
	item.MaxLumens = nullInt(maxLumens)
	item.SustainedLumens = nullInt(sustainedLumens)
	item.MaxCandela = nullInt(maxCandela)
	item.BeamDistanceM = nullInt(beam)
	item.RuntimeLowMin = nullInt(runtimeLow)
	item.RuntimeMediumMin = nullInt(runtimeMedium)
	item.RuntimeHighMin = nullInt(runtimeHi)
	item.RuntimeTurboMin = nullInt(runtimeTurbo)
	item.Runtime500Min = nullInt(runtime500)
	item.TurboStepdownSec = nullInt(turboStepdown)
	item.BeamPattern = nullString(beamPattern)
	item.RechargeType = nullString(rechargeType)
	item.BatteryReplaceable = nullBool(batteryReplaceable)
	item.Waterproof = nullString(ip)
	item.WeightG = nullFloat(weight)
	item.LengthMM = nullFloat(lengthMM)
	item.HeadDiameterMM = nullFloat(headMM)
	item.BodyDiameterMM = nullFloat(bodyMM)
	item.ImpactResistance = nullFloat(impact)
	item.BodyMaterial = nullString(bodyMaterial)
	item.USBCRechargeable = nullBool(usbC)
	item.BatteryIncluded = nullBool(batteryIncluded)
	item.BatteryRech = nullBool(batteryRechargeable)
	item.HasStrobe = nullBool(hasStrobe)
	item.HasMemoryMode = nullBool(hasMemoryMode)
	item.HasLockout = nullBool(hasLockout)
	item.HasMoonlightMode = nullBool(hasMoonlight)
	item.HasMagTailcap = nullBool(hasMagTailcap)
	item.HasPocketClip = nullBool(hasPocketClip)
	item.SwitchType = nullString(switchType)
	item.HasTailSwitch = switchHas(item.SwitchType, "tail")
	item.HasSideSwitch = switchHas(item.SwitchType, "side")
	item.LEDModel = nullString(ledModel)
	item.CRI = nullInt(cri)
	item.CCTMinK = nullInt(cctMinK)
	item.CCTMaxK = nullInt(cctMaxK)
	item.PriceUSD = nullFloat(price)
	item.InStock = nullBool(amazonInStock)
	item.AvailabilityStatus = availabilityStatus(amazonInStock)
	item.AmazonRatingCount = nullInt(amazonRatingCount)
	item.AmazonAverageRating = nullFloat(amazonAvgRating)
	item.PriceLastUpdatedAt = nullTimeString(priceUpdatedAt)
	item.AmazonLastSyncedAt = nullTimeString(amazonSyncedAt)
	item.OverallScore = nullFloat(overall)
	item.TacticalScore = nullFloat(tactical)
	item.EDCScore = nullFloat(edc)
	item.ValueScore = nullFloat(value)
	item.ThrowScore = nullFloat(throw)
	item.FloodScore = nullFloat(flood)
	item.MetricBreakdown = decodeMetricBreakdown(metricBreakdownJSON)
	item.BatteryTypes = decodeJSONStringArray(batteryTypesJSON)
	item.ImageURLs = decodeJSONStringArray(imageURLsJSON)
	item.Modes = decodeModesJSON(modesJSON)
	item.UseCaseTags = decodeJSONStringArray(useCaseTagsJSON)
	
	// FLR-QA-01 retest #5: Attach in_stock_alternate for detail endpoint consistency with FE CTA
	hasValidAffiliateURL := item.AmazonURL != nil && *item.AmazonURL != ""
	needsAlternate := item.AvailabilityStatus != "in_stock" || !hasValidAffiliateURL
	if needsAlternate {
		// Try confidence-ordered non-specialty use_cases until one yields an alternate
		// If highest-confidence tag (e.g. law-enforcement) has no in-stock candidate,
		// try next tag (e.g. tactical), then fall back to overall
		overallScore := 0.0
		if item.OverallScore != nil {
			overallScore = *item.OverallScore
		}
		
		// Try each non-specialty use_case in confidence order
		useCases, err := s.getNonSpecialtyUseCases(ctx, item.ID)
		if err == nil && len(useCases) > 0 {
			for _, useCase := range useCases {
				alternate, err := s.findInStockAlternate(ctx, useCase, item.ID, overallScore)
				if err == nil && alternate != nil {
					item.InStockAlternate = alternate
					break
				}
			}
		}
		
		// Fallback to overall if no alternate found from specific use_cases
		if item.InStockAlternate == nil {
			alternate, err := s.findInStockAlternate(ctx, "overall", item.ID, overallScore)
			if err == nil && alternate != nil {
				item.InStockAlternate = alternate
			}
		}
		
		// Also populate InStockAlternates with up to 3 alternatives for unavailable products
		// This supports the "Not currently sold on Amazon" display with multiple alternatives
		if len(useCases) > 0 {
			for _, useCase := range useCases {
				alternates, err := s.findInStockAlternates(ctx, useCase, item.ID, overallScore, 3)
				if err == nil && len(alternates) > 0 {
					item.InStockAlternates = alternates
					break
				}
			}
		}
		
		// Fallback to overall if no alternates found from specific use_cases
		if len(item.InStockAlternates) == 0 {
			alternates, err := s.findInStockAlternates(ctx, "overall", item.ID, overallScore, 3)
			if err == nil && len(alternates) > 0 {
				item.InStockAlternates = alternates
			}
		}
	}
	
	return item, nil
}

func (s *Server) getFlashlightBySlugUnfiltered(ctx context.Context, slug string) (flashlightDetail, error) {
	query := `
WITH latest_run AS (
	SELECT id
	FROM scoring_runs
	WHERE status = 'completed'
	ORDER BY completed_at DESC NULLS LAST, id DESC
	LIMIT 1
),
latest_price AS (
	SELECT p.flashlight_id, p.price, p.in_stock, p.captured_at
	FROM flashlight_price_snapshots p
	WHERE p.flashlight_id = (SELECT id FROM flashlights WHERE slug = $1 AND is_active = TRUE)
	  AND p.currency_code = 'USD'
	ORDER BY p.captured_at DESC, p.id DESC
	LIMIT 1
),
latest_amazon AS (
	SELECT aps.flashlight_id, aps.rating_count, aps.average_rating, aps.captured_at
	FROM amazon_product_snapshots aps
	WHERE aps.flashlight_id = (SELECT id FROM flashlights WHERE slug = $1 AND is_active = TRUE)
	ORDER BY aps.captured_at DESC
	LIMIT 1
),
latest_affiliate AS (
	SELECT a.flashlight_id, a.affiliate_url, a.asin
	FROM affiliate_links a
	WHERE a.flashlight_id = (SELECT id FROM flashlights WHERE slug = $1 AND is_active = TRUE)
	  AND a.provider = 'amazon'
	  AND a.region_code = 'US'
	  AND a.is_active = TRUE
	ORDER BY a.is_primary DESC, a.updated_at DESC, a.id DESC
	LIMIT 1
),
latest_scores AS (
	SELECT
		MAX(CASE WHEN sp.slug = 'overall' THEN fs.score END) AS overall_score,
		MAX(CASE WHEN sp.slug = 'tactical' THEN fs.score END) AS tactical_score,
		MAX(CASE WHEN sp.slug = 'edc' THEN fs.score END) AS edc_score,
		MAX(CASE WHEN sp.slug = 'value' THEN fs.score END) AS value_score,
		MAX(CASE WHEN sp.slug = 'throw' THEN fs.score END) AS throw_score,
		MAX(CASE WHEN sp.slug = 'flood' THEN fs.score END) AS flood_score,
		(
			SELECT fs2.metric_breakdown
			FROM flashlight_scores fs2
			JOIN scoring_profiles sp2 ON sp2.id = fs2.profile_id
			WHERE fs2.run_id = (SELECT id FROM latest_run)
			  AND fs2.flashlight_id = (SELECT id FROM flashlights WHERE slug = $1 AND is_active = TRUE)
			  AND sp2.slug = 'overall'
			LIMIT 1
		) AS metric_breakdown
	FROM flashlight_scores fs
	JOIN scoring_profiles sp ON sp.id = fs.profile_id
	JOIN latest_run lr ON lr.id = fs.run_id
	WHERE fs.flashlight_id = (SELECT id FROM flashlights WHERE slug = $1 AND is_active = TRUE)
)
SELECT
	f.id,
	b.name,
	f.name,
	f.slug,
	f.model_code,
	b.slug,
	b.website_url,
	b.country_code,
	EXTRACT(YEAR FROM f.launch_date)::INTEGER,
	f.msrp_usd,
	f.manufacturer_url,
	f.description,
	(
		SELECT m.url
		FROM flashlight_media m
		WHERE m.flashlight_id = f.id
		  AND m.media_type = 'image'
		ORDER BY m.sort_order ASC, m.id ASC
		LIMIT 1
	) AS image_url,
	(SELECT affiliate_url FROM latest_affiliate),
	(SELECT asin FROM latest_affiliate),
	s.max_lumens,
	s.sustained_lumens,
	s.max_candela,
	s.beam_distance_m,
	s.runtime_low_min,
	s.runtime_medium_min,
	s.runtime_high_min,
	s.runtime_turbo_min,
	s.runtime_500_min,
	s.turbo_stepdown_sec,
	s.beam_pattern,
	s.recharge_type,
	s.battery_replaceable,
	s.waterproof_rating,
	s.weight_g,
	s.length_mm,
	s.head_diameter_mm,
	s.body_diameter_mm,
	s.impact_resistance_m,
	s.body_material,
	s.usb_c_rechargeable,
	s.battery_included,
	s.battery_rechargeable,
	s.has_strobe,
	s.has_memory_mode,
	s.has_lockout,
	s.has_moonlight_mode,
	s.has_magnetic_tailcap,
	s.has_pocket_clip,
	s.switch_type,
	s.led_model,
	s.cri,
	s.cct_min_k,
	s.cct_max_k,
	(SELECT price FROM latest_price),
	(SELECT in_stock FROM latest_price),
	(SELECT captured_at FROM latest_price),
	(SELECT rating_count FROM latest_amazon),
	(SELECT average_rating FROM latest_amazon),
	(SELECT captured_at FROM latest_amazon),
	(SELECT overall_score FROM latest_scores),
	(SELECT tactical_score FROM latest_scores),
	(SELECT edc_score FROM latest_scores),
	(SELECT value_score FROM latest_scores),
	(SELECT throw_score FROM latest_scores),
	(SELECT flood_score FROM latest_scores),
	(SELECT metric_breakdown FROM latest_scores),
	COALESCE(
		(
			SELECT json_agg(bt.code ORDER BY bt.code)
			FROM flashlight_battery_compatibility fbc
			JOIN battery_types bt ON bt.id = fbc.battery_type_id
			WHERE fbc.flashlight_id = f.id
		),
		'[]'::json
	) AS battery_types,
	COALESCE(
		(
			SELECT json_agg(m.url ORDER BY m.sort_order, m.id)
			FROM flashlight_media m
			WHERE m.flashlight_id = f.id
			  AND m.media_type = 'image'
		),
		'[]'::json
	) AS image_urls,
	COALESCE(
		(
			SELECT json_agg(
				json_build_object(
					'name', fm.mode_name,
					'output_lumens', fm.output_lumens,
					'runtime_min', fm.runtime_min,
					'candela', fm.candela,
					'beam_distance_m', fm.beam_distance_m
				)
				ORDER BY fm.mode_order ASC, fm.id ASC
			)
			FROM flashlight_modes fm
			WHERE fm.flashlight_id = f.id
		),
		'[]'::json
	) AS modes,
	COALESCE(
		(
			SELECT json_agg(u.slug ORDER BY u.slug)
			FROM flashlight_use_cases fuc
			JOIN use_cases u ON u.id = fuc.use_case_id
			WHERE fuc.flashlight_id = f.id
		),
		'[]'::json
	) AS use_case_tags
FROM flashlights f
JOIN brands b ON b.id = f.brand_id
LEFT JOIN flashlight_specs s ON s.flashlight_id = f.id
WHERE f.slug = $1
  AND f.is_active = TRUE
`

	var (
		item                                                                                                                                                        flashlightDetail
		modelCode, desc, imageURL, ip, amazonURL, asin, switchType, ledModel, beamPattern, rechargeType, bodyMaterial, brandSlug, brandWebsiteURL, brandCountryCode, manufacturerURL sql.NullString
		releaseYear, maxLumens, sustainedLumens, maxCandela, beam, runtimeLow, runtimeMedium, runtimeHi, runtimeTurbo, runtime500, turboStepdown, cri               sql.NullInt64
		cctMinK, cctMaxK                                                                                                                                            sql.NullInt64
		msrpUSD, weight, lengthMM, headMM, bodyMM, impact, price, amazonAvgRating, overall, tactical, edc, value, throw, flood                                      sql.NullFloat64
		batteryReplaceable, usbC, batteryIncluded, batteryRechargeable, amazonInStock                                                                               sql.NullBool
		hasStrobe, hasMemoryMode, hasLockout, hasMoonlight, hasMagTailcap, hasPocketClip                                                                            sql.NullBool
		priceUpdatedAt, amazonSyncedAt                                                                                                                              sql.NullTime
		amazonRatingCount                                                                                                                                           sql.NullInt64
		batteryTypesJSON, imageURLsJSON, modesJSON, useCaseTagsJSON, metricBreakdownJSON                                                                            []byte
	)

	if err := s.db.QueryRowContext(ctx, query, slug).Scan(
		&item.ID,
		&item.Brand,
		&item.Name,
		&item.Slug,
		&modelCode,
		&brandSlug,
		&brandWebsiteURL,
		&brandCountryCode,
		&releaseYear,
		&msrpUSD,
		&manufacturerURL,
		&desc,
		&imageURL,
		&amazonURL,
		&asin,
		&maxLumens,
		&sustainedLumens,
		&maxCandela,
		&beam,
		&runtimeLow,
		&runtimeMedium,
		&runtimeHi,
		&runtimeTurbo,
		&runtime500,
		&turboStepdown,
		&beamPattern,
		&rechargeType,
		&batteryReplaceable,
		&ip,
		&weight,
		&lengthMM,
		&headMM,
		&bodyMM,
		&impact,
		&bodyMaterial,
		&usbC,
		&batteryIncluded,
		&batteryRechargeable,
		&hasStrobe,
		&hasMemoryMode,
		&hasLockout,
		&hasMoonlight,
		&hasMagTailcap,
		&hasPocketClip,
		&switchType,
		&ledModel,
		&cri,
		&cctMinK,
		&cctMaxK,
		&price,
		&amazonInStock,
		&priceUpdatedAt,
		&amazonRatingCount,
		&amazonAvgRating,
		&amazonSyncedAt,
		&overall,
		&tactical,
		&edc,
		&value,
		&throw,
		&flood,
		&metricBreakdownJSON,
		&batteryTypesJSON,
		&imageURLsJSON,
		&modesJSON,
		&useCaseTagsJSON,
	); err != nil {
		return flashlightDetail{}, err
	}

	if modelCode.Valid {
		item.ModelCode = &modelCode.String
	}
	if brandSlug.Valid {
		item.BrandSlug = &brandSlug.String
	}
	if brandWebsiteURL.Valid {
		item.BrandWebsiteURL = &brandWebsiteURL.String
	}
	if brandCountryCode.Valid {
		item.BrandCountryCode = &brandCountryCode.String
	}
	if releaseYear.Valid {
		item.ReleaseYear = &releaseYear.Int64
	}
	if msrpUSD.Valid {
		item.MSRPUSD = &msrpUSD.Float64
	}
	if manufacturerURL.Valid {
		item.ManufacturerURL = &manufacturerURL.String
	}
	if desc.Valid {
		item.Description = &desc.String
	}
	if imageURL.Valid {
		item.ImageURL = &imageURL.String
	}
	if amazonURL.Valid {
		item.AmazonURL = &amazonURL.String
	}
	if asin.Valid {
		item.ASIN = &asin.String
	}
	if maxLumens.Valid {
		item.MaxLumens = &maxLumens.Int64
	}
	if sustainedLumens.Valid {
		item.SustainedLumens = &sustainedLumens.Int64
	}
	if maxCandela.Valid {
		item.MaxCandela = &maxCandela.Int64
	}
	if beam.Valid {
		item.BeamDistanceM = &beam.Int64
	}
	if runtimeLow.Valid {
		item.RuntimeLowMin = &runtimeLow.Int64
	}
	if runtimeMedium.Valid {
		item.RuntimeMediumMin = &runtimeMedium.Int64
	}
	if runtimeHi.Valid {
		item.RuntimeHighMin = &runtimeHi.Int64
	}
	if runtimeTurbo.Valid {
		item.RuntimeTurboMin = &runtimeTurbo.Int64
	}
	if runtime500.Valid {
		item.Runtime500Min = &runtime500.Int64
	}
	if turboStepdown.Valid {
		item.TurboStepdownSec = &turboStepdown.Int64
	}
	if beamPattern.Valid {
		item.BeamPattern = &beamPattern.String
	}
	if rechargeType.Valid {
		item.RechargeType = &rechargeType.String
	}
	if batteryReplaceable.Valid {
		item.BatteryReplaceable = &batteryReplaceable.Bool
	}
	if ip.Valid {
		item.Waterproof = &ip.String
	}
	if weight.Valid {
		item.WeightG = &weight.Float64
	}
	if lengthMM.Valid {
		item.LengthMM = &lengthMM.Float64
	}
	if headMM.Valid {
		item.HeadDiameterMM = &headMM.Float64
	}
	if bodyMM.Valid {
		item.BodyDiameterMM = &bodyMM.Float64
	}
	if impact.Valid {
		item.ImpactResistance = &impact.Float64
	}
	if bodyMaterial.Valid {
		item.BodyMaterial = &bodyMaterial.String
	}
	if usbC.Valid {
		item.USBCRechargeable = &usbC.Bool
	}
	if batteryIncluded.Valid {
		item.BatteryIncluded = &batteryIncluded.Bool
	}
	if batteryRechargeable.Valid {
		item.BatteryRech = &batteryRechargeable.Bool
	}
	if hasStrobe.Valid {
		item.HasStrobe = &hasStrobe.Bool
	}
	if hasMemoryMode.Valid {
		item.HasMemoryMode = &hasMemoryMode.Bool
	}
	if hasLockout.Valid {
		item.HasLockout = &hasLockout.Bool
	}
	if hasMoonlight.Valid {
		item.HasMoonlightMode = &hasMoonlight.Bool
	}
	if hasMagTailcap.Valid {
		item.HasMagTailcap = &hasMagTailcap.Bool
	}
	if hasPocketClip.Valid {
		item.HasPocketClip = &hasPocketClip.Bool
	}
	if switchType.Valid {
		item.SwitchType = &switchType.String
	}
	if ledModel.Valid {
		item.LEDModel = &ledModel.String
	}
	if cri.Valid {
		item.CRI = &cri.Int64
	}
	if cctMinK.Valid {
		item.CCTMinK = &cctMinK.Int64
	}
	if cctMaxK.Valid {
		item.CCTMaxK = &cctMaxK.Int64
	}
	if price.Valid {
		item.PriceUSD = &price.Float64
	}
	if amazonInStock.Valid {
		item.InStock = &amazonInStock.Bool
	}
	if priceUpdatedAt.Valid {
		s := priceUpdatedAt.Time.UTC().Format(time.RFC3339)
		item.PriceLastUpdatedAt = &s
	}
	if amazonRatingCount.Valid {
		item.AmazonRatingCount = &amazonRatingCount.Int64
	}
	if amazonAvgRating.Valid {
		item.AmazonAverageRating = &amazonAvgRating.Float64
	}
	if amazonSyncedAt.Valid {
		s := amazonSyncedAt.Time.UTC().Format(time.RFC3339)
		item.AmazonLastSyncedAt = &s
	}
	if overall.Valid {
		item.OverallScore = &overall.Float64
	}
	if tactical.Valid {
		item.TacticalScore = &tactical.Float64
	}
	if edc.Valid {
		item.EDCScore = &edc.Float64
	}
	if value.Valid {
		item.ValueScore = &value.Float64
	}
	if throw.Valid {
		item.ThrowScore = &throw.Float64
	}
	if flood.Valid {
		item.FloodScore = &flood.Float64
	}
	item.AvailabilityStatus = availabilityStatus(amazonInStock)
	item.MetricBreakdown = decodeMetricBreakdown(metricBreakdownJSON)
	item.BatteryTypes = decodeJSONStringArray(batteryTypesJSON)
	item.ImageURLs = decodeJSONStringArray(imageURLsJSON)
	item.Modes = decodeModesJSON(modesJSON)
	item.UseCaseTags = decodeJSONStringArray(useCaseTagsJSON)
	
	return item, nil
}

func (s *Server) compareFlashlights(ctx context.Context, ids []int64) ([]flashlightItem, error) {
	ph := makePlaceholders(1, len(ids))
	args := make([]any, 0, len(ids))
	for _, id := range ids {
		args = append(args, id)
	}

	query := fmt.Sprintf(`
WITH latest_run AS (
	SELECT id
	FROM scoring_runs
	WHERE status = 'completed'
	ORDER BY completed_at DESC NULLS LAST, id DESC
	LIMIT 1
),
latest_price AS (
	SELECT DISTINCT ON (p.flashlight_id)
		p.flashlight_id,
		p.price,
		p.in_stock,
		p.captured_at
	FROM flashlight_price_snapshots p
	WHERE p.currency_code = 'USD'
	ORDER BY p.flashlight_id, p.captured_at DESC, p.id DESC
),
latest_affiliate AS (
	SELECT DISTINCT ON (a.flashlight_id)
		a.flashlight_id,
		a.affiliate_url
	FROM affiliate_links a
	WHERE a.provider = 'amazon'
	  AND a.region_code = 'US'
	  AND a.is_active = TRUE
	ORDER BY a.flashlight_id, a.is_primary DESC, a.updated_at DESC, a.id DESC
),
latest_media AS (
	SELECT DISTINCT ON (m.flashlight_id)
		m.flashlight_id,
		m.url
	FROM flashlight_media m
	WHERE m.media_type = 'image'
	ORDER BY m.flashlight_id, m.sort_order ASC, m.id ASC
),
latest_scores AS (
	SELECT
		fs.flashlight_id,
		MAX(CASE WHEN sp.slug = 'overall' THEN fs.score END) AS overall_score,
		MAX(CASE WHEN sp.slug = 'tactical' THEN fs.score END) AS tactical_score,
		MAX(CASE WHEN sp.slug = 'edc' THEN fs.score END) AS edc_score,
		MAX(CASE WHEN sp.slug = 'value' THEN fs.score END) AS value_score,
		MAX(CASE WHEN sp.slug = 'throw' THEN fs.score END) AS throw_score,
		MAX(CASE WHEN sp.slug = 'flood' THEN fs.score END) AS flood_score
	FROM flashlight_scores fs
	JOIN scoring_profiles sp ON sp.id = fs.profile_id
	JOIN latest_run lr ON lr.id = fs.run_id
	GROUP BY fs.flashlight_id
),
battery_agg AS (
	SELECT
		fbc.flashlight_id,
		json_agg(bt.code ORDER BY bt.code) AS battery_types
	FROM flashlight_battery_compatibility fbc
	JOIN battery_types bt ON bt.id = fbc.battery_type_id
	GROUP BY fbc.flashlight_id
),
use_case_agg AS (
	SELECT
		fuc.flashlight_id,
		json_agg(u.slug ORDER BY u.slug) AS use_case_tags
	FROM flashlight_use_cases fuc
	JOIN use_cases u ON u.id = fuc.use_case_id
	GROUP BY fuc.flashlight_id
)
SELECT
	f.id,
	b.name,
	f.name,
	f.slug,
	f.model_code,
	f.description,
	lm.url,
	la.affiliate_url,
	s.max_lumens,
	s.max_candela,
	s.beam_distance_m,
	s.runtime_high_min,
	s.waterproof_rating,
	s.weight_g,
	s.switch_type,
	s.led_model,
	lp.price,
	lp.in_stock,
	lp.captured_at,
	ls.overall_score,
	ls.tactical_score,
	ls.edc_score,
	ls.value_score,
	ls.throw_score,
	ls.flood_score,
	COALESCE(ba.battery_types, '[]'::json),
	COALESCE(uca.use_case_tags, '[]'::json)
FROM flashlights f
JOIN brands b ON b.id = f.brand_id
LEFT JOIN flashlight_specs s ON s.flashlight_id = f.id
LEFT JOIN latest_price lp ON lp.flashlight_id = f.id
LEFT JOIN latest_affiliate la ON la.flashlight_id = f.id
LEFT JOIN latest_media lm ON lm.flashlight_id = f.id
LEFT JOIN latest_scores ls ON ls.flashlight_id = f.id
LEFT JOIN battery_agg ba ON ba.flashlight_id = f.id
LEFT JOIN use_case_agg uca ON uca.flashlight_id = f.id
WHERE f.id IN (%s)
ORDER BY f.id ASC
`, ph)

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]flashlightItem, 0, len(ids))
	for rows.Next() {
		var (
			item                                               flashlightItem
			maxLumens, maxCandela, beam, runtimeHi             sql.NullInt64
			modelCode, description, imageURL                   sql.NullString
			ip, amazonURL, switchType, ledModel                sql.NullString
			weight                                             sql.NullFloat64
			price, overall, tactical, edc, value, throw, flood sql.NullFloat64
			priceUpdatedAt                                     sql.NullTime
			amazonInStock                                      sql.NullBool
			batteryTypesJSON, useCaseTagsJSON                  []byte
		)
		if err := rows.Scan(
			&item.ID,
			&item.Brand,
			&item.Name,
			&item.Slug,
			&modelCode,
			&description,
			&imageURL,
			&amazonURL,
			&maxLumens,
			&maxCandela,
			&beam,
			&runtimeHi,
			&ip,
			&weight,
			&switchType,
			&ledModel,
			&price,
			&amazonInStock,
			&priceUpdatedAt,
			&overall,
			&tactical,
			&edc,
			&value,
			&throw,
			&flood,
			&batteryTypesJSON,
			&useCaseTagsJSON,
		); err != nil {
			return nil, err
		}
		item.ModelCode = nullString(modelCode)
		item.Description = nullString(description)
		item.ImageURL = nullString(imageURL)
		item.AmazonURL = nullString(amazonURL)
		item.MaxLumens = nullInt(maxLumens)
		item.MaxCandela = nullInt(maxCandela)
		item.BeamDistanceM = nullInt(beam)
		item.RuntimeHighMin = nullInt(runtimeHi)
		item.Waterproof = nullString(ip)
		item.WeightG = nullFloat(weight)
		item.SwitchType = nullString(switchType)
		item.LEDModel = nullString(ledModel)
		item.PriceUSD = nullFloat(price)
		item.InStock = nullBool(amazonInStock)
		item.AvailabilityStatus = availabilityStatus(amazonInStock)
		item.PriceLastUpdatedAt = nullTimeString(priceUpdatedAt)
		item.OverallScore = nullFloat(overall)
		item.TacticalScore = nullFloat(tactical)
		item.EDCScore = nullFloat(edc)
		item.ValueScore = nullFloat(value)
		item.ThrowScore = nullFloat(throw)
		item.FloodScore = nullFloat(flood)
		item.BatteryTypes = decodeJSONStringArray(batteryTypesJSON)
		item.UseCaseTags = decodeJSONStringArray(useCaseTagsJSON)
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Attach in-stock alternates for out-of-stock or missing affiliate items
	for i := range items {
		hasValidAffiliateURL := items[i].AmazonURL != nil && *items[i].AmazonURL != ""
		needsAlternate := items[i].AvailabilityStatus != "in_stock" || !hasValidAffiliateURL
		
		if needsAlternate {
			overallScore := 0.0
			if items[i].OverallScore != nil {
				overallScore = *items[i].OverallScore
			}
			
			// Try each non-specialty use_case in confidence order
			useCases, err := s.getNonSpecialtyUseCases(ctx, items[i].ID)
			if err == nil && len(useCases) > 0 {
				for _, useCase := range useCases {
					alternate, err := s.findInStockAlternate(ctx, useCase, items[i].ID, overallScore)
					if err == nil && alternate != nil {
						items[i].InStockAlternate = alternate
						break
					}
				}
			}
			
			// Fallback to overall if no alternate found from specific use_cases
			if items[i].InStockAlternate == nil {
				alternate, err := s.findInStockAlternate(ctx, "overall", items[i].ID, overallScore)
				if err == nil && alternate != nil {
					items[i].InStockAlternate = alternate
				}
			}
		}
	}

	return items, nil
}

func (s *Server) rankings(ctx context.Context, useCase string, page, pageSize int) ([]rankedResponse, int, error) {
	offset := (page - 1) * pageSize

	// FLR-QA-01 nit #3: Apply lumen filter to all use_case queries EXCEPT when requested useCase is specialty
	lumenFilter := ""
	if useCase != "penlight" && useCase != "keychain" && useCase != "toy" {
		lumenFilter = `
	  AND (s.max_lumens IS NULL OR s.max_lumens >= 100)`
	}

	// FLR-QA-01: For overall, also exclude specialty use_cases
	overallFilter := ""
	if useCase == "overall" {
		overallFilter = `
	  AND NOT EXISTS (
		SELECT 1
		FROM flashlight_use_cases fuc
		JOIN use_cases uc ON uc.id = fuc.use_case_id
		WHERE fuc.flashlight_id = f.id
		  AND uc.slug IN ('penlight', 'keychain', 'toy')
	  )`
	}

	// FLR-QA-01 nit #1: Over-fetch to allow for filtering OOS without alternates
	fetchLimit := pageSize * 3 // Fetch 3x to ensure enough after filtering

	query := fmt.Sprintf(`
WITH latest_run AS (
	SELECT id
	FROM scoring_runs
	WHERE status = 'completed'
	ORDER BY completed_at DESC NULLS LAST, id DESC
	LIMIT 1
),
selected_profile AS (
	SELECT id, slug
	FROM scoring_profiles
	WHERE slug = $1
	LIMIT 1
),
latest_price AS (
	SELECT DISTINCT ON (p.flashlight_id)
		p.flashlight_id,
		p.price,
		p.in_stock
	FROM flashlight_price_snapshots p
	WHERE p.currency_code = 'USD'
	ORDER BY p.flashlight_id, p.captured_at DESC
),
latest_scores AS (
	SELECT
		fs.flashlight_id,
		MAX(CASE WHEN sp.slug = 'overall' THEN fs.score END) AS overall_score
	FROM flashlight_scores fs
	JOIN scoring_profiles sp ON sp.id = fs.profile_id
	JOIN latest_run lr ON lr.id = fs.run_id
	GROUP BY fs.flashlight_id
),
ranked_data AS (
	SELECT
		f.id,
		b.name AS brand_name,
		f.name,
		f.slug,
		COALESCE(fs.score, 0) AS score,
		COALESCE(los.overall_score, 0) AS overall_score,
		sp.slug AS profile_slug,
		lp.in_stock,
		lp.price,
		s.max_lumens,
		s.beam_distance_m,
		s.waterproof_rating,
		lm.url AS image_url,
		la.affiliate_url,
		ROW_NUMBER() OVER (
			ORDER BY
				COALESCE(fs.score, 0) DESC,
				f.id ASC
		) AS rank_position,
		ROW_NUMBER() OVER (
			ORDER BY
				COALESCE(fs.score, 0) DESC,
				f.id ASC
		) AS rank_position_raw
	FROM flashlights f
	JOIN brands b ON b.id = f.brand_id
	LEFT JOIN flashlight_specs s ON s.flashlight_id = f.id
	LEFT JOIN latest_price lp ON lp.flashlight_id = f.id
	LEFT JOIN latest_scores los ON los.flashlight_id = f.id
	JOIN selected_profile sp ON TRUE
	LEFT JOIN flashlight_scores fs ON fs.flashlight_id = f.id
		AND fs.profile_id = sp.id
		AND fs.run_id = (SELECT id FROM latest_run)
	LEFT JOIN LATERAL (
		SELECT m.url
		FROM flashlight_media m
		WHERE m.flashlight_id = f.id
		  AND m.media_type = 'image'
		ORDER BY m.sort_order ASC, m.id ASC
		LIMIT 1
	) lm ON TRUE
	LEFT JOIN LATERAL (
		SELECT al.affiliate_url
		FROM affiliate_links al
		WHERE al.flashlight_id = f.id
		  AND al.provider = 'amazon'
		  AND al.region_code = 'US'
		  AND al.is_active = TRUE
		ORDER BY al.is_primary DESC, al.updated_at DESC, al.id DESC
		LIMIT 1
	) la ON TRUE
	WHERE f.is_active = TRUE
	  AND lp.in_stock = TRUE
	  AND la.affiliate_url IS NOT NULL
	  AND la.affiliate_url != ''
%s%s
)
SELECT
	rank_position,
	rank_position_raw,
	score,
	overall_score,
	profile_slug,
	id,
	brand_name,
	name,
	slug,
	image_url,
	affiliate_url,
	max_lumens,
	beam_distance_m,
	waterproof_rating,
	price,
	in_stock
FROM ranked_data
ORDER BY rank_position ASC
LIMIT $2 OFFSET $3
`, overallFilter, lumenFilter)

	rows, err := s.db.QueryContext(ctx, query, useCase, fetchLimit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	type itemWithScore struct {
		item         rankedResponse
		overallScore float64
	}
	candidates := make([]itemWithScore, 0, fetchLimit)
	
	for rows.Next() {
		var (
			item                            rankedResponse
			overallScore                    float64
			imageURL, amazonURL, waterproof sql.NullString
			maxLumens, beamDist             sql.NullInt64
			price                           sql.NullFloat64
			inStock                         sql.NullBool
		)
		if err := rows.Scan(
			&item.RankPosition,
			&item.RankPositionRaw,
			&item.Score,
			&overallScore,
			&item.Profile,
			&item.Flashlight.ID,
			&item.Flashlight.Brand,
			&item.Flashlight.Name,
			&item.Flashlight.Slug,
			&imageURL,
			&amazonURL,
			&maxLumens,
			&beamDist,
			&waterproof,
			&price,
			&inStock,
		); err != nil {
			return nil, 0, err
		}
		item.Score = math.Round(item.Score*10) / 10
		item.Flashlight.ImageURL = nullString(imageURL)
		item.Flashlight.AmazonURL = nullString(amazonURL)
		item.Flashlight.MaxLumens = nullInt(maxLumens)
		item.Flashlight.BeamDistanceM = nullInt(beamDist)
		item.Flashlight.WaterproofRating = nullString(waterproof)
		item.Flashlight.InStock = nullBool(inStock)
		item.Flashlight.AvailabilityStatus = availabilityStatus(inStock)
		if price.Valid {
			item.Flashlight.PriceUSD = &price.Float64
		}
		candidates = append(candidates, itemWithScore{item: item, overallScore: overallScore})
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	// Filter out products without valid purchase CTAs (out of stock OR missing affiliate URL)
	// Shopping/discovery listings show only currently purchasable products
	out := make([]rankedResponse, 0, pageSize)
	for _, iws := range candidates {
		if len(out) >= pageSize {
			break
		}
		
		item := iws.item
		hasValidAffiliateURL := item.Flashlight.AmazonURL != nil && *item.Flashlight.AmazonURL != ""
		isCurrentlyPurchasable := item.Flashlight.AvailabilityStatus == "in_stock" && hasValidAffiliateURL
		
		if isCurrentlyPurchasable {
			out = append(out, item)
		}
		// Out-of-stock products excluded from rankings
	}

	// Count only in-stock products with active affiliate links
	countQuery := `
SELECT COUNT(*)
FROM flashlights f
JOIN flashlight_specs s ON s.flashlight_id = f.id
LEFT JOIN (
	SELECT DISTINCT ON (p.flashlight_id)
		p.flashlight_id,
		p.in_stock
	FROM flashlight_price_snapshots p
	WHERE p.currency_code = 'USD'
	ORDER BY p.flashlight_id, p.captured_at DESC
) lp ON lp.flashlight_id = f.id
LEFT JOIN (
	SELECT DISTINCT ON (al.flashlight_id)
		al.flashlight_id,
		al.affiliate_url
	FROM affiliate_links al
	WHERE al.provider = 'amazon'
	  AND al.region_code = 'US'
	  AND al.is_active = TRUE
	ORDER BY al.flashlight_id, al.is_primary DESC, al.updated_at DESC
) la ON la.flashlight_id = f.id
WHERE f.is_active = TRUE
  AND lp.in_stock = TRUE
  AND la.affiliate_url IS NOT NULL
  AND la.affiliate_url != ''
`
	var total int
	if err := s.db.QueryRowContext(ctx, countQuery).Scan(&total); err != nil {
		return nil, 0, err
	}

	return out, total, nil
}

func (s *Server) findInStockAlternate(ctx context.Context, useCase string, excludeID int64, sourceOverallScore float64) (*inStockAlternate, error) {
	// Alt ladder: 
	// 1. Primary: same use_case, in-stock, with affiliate_url (highest-ranked)
	// 2. Fallback: sibling in same family (weapon-mount → tactical), closest overall_score match
	// 3. If still null: return nil (item should be demoted from featured)
	
	// First try: same use_case, highest-ranked
	alternate, err := s.findInStockAlternateForUseCase(ctx, useCase, excludeID, sourceOverallScore, false)
	if err != nil {
		return nil, err
	}
	if alternate != nil {
		return alternate, nil
	}

	// Second try: family fallback, closest overall_score
	familyUseCase := mapUseCaseToFamily(useCase)
	if familyUseCase != "" && familyUseCase != useCase {
		alternate, err = s.findInStockAlternateForUseCase(ctx, familyUseCase, excludeID, sourceOverallScore, true)
		if err != nil {
			return nil, err
		}
		if alternate != nil {
			return alternate, nil
		}
	}

	// No alternate found
	return nil, nil
}

func (s *Server) findInStockAlternates(ctx context.Context, useCase string, excludeID int64, sourceOverallScore float64, limit int) ([]inStockAlternate, error) {
	// Find multiple in-stock alternatives with the same logic as findInStockAlternate
	// but return up to 'limit' results instead of just one.
	
	var alternates []inStockAlternate
	
	// First try: same use_case, highest-ranked (get up to limit)
	alts, err := s.findInStockAlternatesForUseCase(ctx, useCase, excludeID, sourceOverallScore, false, limit)
	if err != nil {
		return nil, err
	}
	alternates = append(alternates, alts...)
	
	// If we have enough alternates, return
	if len(alternates) >= limit {
		return alternates[:limit], nil
	}
	
	// Second try: family fallback, closest overall_score
	familyUseCase := mapUseCaseToFamily(useCase)
	if familyUseCase != "" && familyUseCase != useCase && len(alternates) < limit {
		alts, err = s.findInStockAlternatesForUseCase(ctx, familyUseCase, excludeID, sourceOverallScore, true, limit-len(alternates))
		if err != nil {
			return alternates, err
		}
		alternates = append(alternates, alts...)
	}
	
	return alternates, nil
}

// mapUseCaseToFamily maps sparse niches to their parent family
func mapUseCaseToFamily(useCase string) string {
	switch useCase {
	case "weapon-mount":
		return "tactical"
	// Add other sparse niche mappings here as needed
	default:
		return ""
	}
}

// getFlashlightPrimaryUseCase returns the primary (highest confidence) use_case for a flashlight
// Used for overall rankings to prefer same-category alternates
func (s *Server) getFlashlightPrimaryUseCase(ctx context.Context, flashlightID int64) (string, error) {
	query := `
SELECT u.slug
FROM flashlight_use_cases fuc
JOIN use_cases u ON u.id = fuc.use_case_id
WHERE fuc.flashlight_id = $1
ORDER BY fuc.confidence DESC, u.slug ASC
LIMIT 1
`
	var slug string
	err := s.db.QueryRowContext(ctx, query, flashlightID).Scan(&slug)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", nil
		}
		return "", err
	}
	return slug, nil
}

// getFlashlightPrimaryNonSpecialtyUseCase returns the highest-confidence non-specialty-like use_case
// Skips diving, camping, search-rescue, penlight, keychain, toy in confidence order
func (s *Server) getFlashlightPrimaryNonSpecialtyUseCase(ctx context.Context, flashlightID int64) (string, error) {
	query := `
SELECT u.slug
FROM flashlight_use_cases fuc
JOIN use_cases u ON u.id = fuc.use_case_id
WHERE fuc.flashlight_id = $1
ORDER BY fuc.confidence DESC, u.slug ASC
`
	rows, err := s.db.QueryContext(ctx, query, flashlightID)
	if err != nil {
		return "", err
	}
	defer rows.Close()
	
	for rows.Next() {
		var slug string
		if err := rows.Scan(&slug); err != nil {
			return "", err
		}
		if !isSpecialtyLikeUseCase(slug) {
			return slug, nil
		}
	}
	
	return "", rows.Err()
}

// getNonSpecialtyUseCases returns all non-specialty-like use_case tags in confidence order
// Used to try multiple tags when finding alternates for detail/compare endpoints
func (s *Server) getNonSpecialtyUseCases(ctx context.Context, flashlightID int64) ([]string, error) {
	query := `
SELECT u.slug
FROM flashlight_use_cases fuc
JOIN use_cases u ON u.id = fuc.use_case_id
WHERE fuc.flashlight_id = $1
ORDER BY fuc.confidence DESC, u.slug ASC
`
	rows, err := s.db.QueryContext(ctx, query, flashlightID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	var useCases []string
	for rows.Next() {
		var slug string
		if err := rows.Scan(&slug); err != nil {
			return nil, err
		}
		if !isSpecialtyLikeUseCase(slug) {
			useCases = append(useCases, slug)
		}
	}
	
	return useCases, rows.Err()
}

// isSpecialtyUseCase returns true if the use_case is a specialty category (penlight, keychain, toy)
func isSpecialtyUseCase(useCase string) bool {
	return useCase == "penlight" || useCase == "keychain" || useCase == "toy"
}

// isSpecialtyLikeUseCase returns true if the use_case is specialty or other niche/off-family tags
// that should not be preferred as primary use_case for alternates
func isSpecialtyLikeUseCase(useCase string) bool {
	return isSpecialtyUseCase(useCase) || useCase == "diving" || useCase == "camping" || useCase == "search-rescue"
}

func (s *Server) findInStockAlternateForUseCase(ctx context.Context, useCase string, excludeID int64, sourceOverallScore float64, matchClosestScore bool) (*inStockAlternate, error) {
	// FLR-QA-01 nit #2: For family fallback, match by closest overall_score
	// For same use_case, match by highest rank
	orderClause := "rank_position ASC"
	if matchClosestScore {
		// Note: use 'id' not 'f.id' — f is scoped to the CTE, not the outer SELECT
		orderClause = fmt.Sprintf("ABS(overall_score - %f) ASC, score DESC, id ASC", sourceOverallScore)
	}

	// FLR-QA-01 retest #5 fix: Require candidate to have the requested use_case tag
	// This prevents diving lights with high tactical scores from being recommended as tactical alts
	// EXCEPT when useCase == "overall" (no "overall" tag exists in DB)
	useCaseFilter := ""
	useCaseParam := -1 // Track which parameter position for the use_case value
	if useCase != "overall" {
		useCaseFilter = `
	  AND EXISTS (
		SELECT 1
		FROM flashlight_use_cases fuc
		JOIN use_cases uc ON uc.id = fuc.use_case_id
		WHERE fuc.flashlight_id = f.id
		  AND uc.slug = $3
	  )`
		useCaseParam = 3
	}

	// FLR-QA-01 retest #3/#4: Exclude specialty use cases when finding alternates for non-specialty categories
	// Specialty: penlight, keychain, toy
	// Non-specialty: tactical, edc, throw, flood, weapon-mount, camping, search-rescue, etc.
	// Retest #4: Also apply lumen filter to prevent penlight-class products (e.g. coast-g20 at 54lm)
	// that are tagged edc/value (not tagged penlight) from being chosen as alts for tactical/EDC
	specialtyExclusion := ""
	lumenFilter := ""
	if !isSpecialtyUseCase(useCase) {
		specialtyExclusion = `
	  AND NOT EXISTS (
		SELECT 1
		FROM flashlight_use_cases fuc
		JOIN use_cases uc ON uc.id = fuc.use_case_id
		WHERE fuc.flashlight_id = f.id
		  AND uc.slug IN ('penlight', 'keychain', 'toy')
	  )`
		lumenFilter = `
	  AND (s.max_lumens IS NULL OR s.max_lumens >= 100)`
	}

	query := fmt.Sprintf(`
WITH latest_run AS (
	SELECT id
	FROM scoring_runs
	WHERE status = 'completed'
	ORDER BY completed_at DESC NULLS LAST, id DESC
	LIMIT 1
),
selected_profile AS (
	SELECT id, slug
	FROM scoring_profiles
	WHERE slug = $1
	LIMIT 1
),
latest_price AS (
	SELECT DISTINCT ON (p.flashlight_id)
		p.flashlight_id,
		p.price,
		p.in_stock
	FROM flashlight_price_snapshots p
	WHERE p.currency_code = 'USD'
	ORDER BY p.flashlight_id, p.captured_at DESC
),
latest_scores AS (
	SELECT
		fs.flashlight_id,
		MAX(CASE WHEN sp.slug = 'overall' THEN fs.score END) AS overall_score
	FROM flashlight_scores fs
	JOIN scoring_profiles sp ON sp.id = fs.profile_id
	JOIN latest_run lr ON lr.id = fs.run_id
	GROUP BY fs.flashlight_id
),
use_case_agg AS (
	SELECT
		fuc.flashlight_id,
		json_agg(u.slug ORDER BY u.slug) AS use_case_tags
	FROM flashlight_use_cases fuc
	JOIN use_cases u ON u.id = fuc.use_case_id
	GROUP BY fuc.flashlight_id
),
ranked_data AS (
	SELECT
		f.id,
		b.name AS brand_name,
		f.name,
		f.slug,
		COALESCE(fs.score, 0) AS score,
		COALESCE(los.overall_score, 0) AS overall_score,
		lm.url AS image_url,
		la.affiliate_url,
		COALESCE(uca.use_case_tags, '[]'::json) AS use_case_tags,
		ROW_NUMBER() OVER (
			ORDER BY
				CASE WHEN lp.in_stock = FALSE THEN 1 ELSE 0 END ASC,
				COALESCE(fs.score, 0) DESC,
				f.id ASC
		) AS rank_position
	FROM flashlights f
	JOIN brands b ON b.id = f.brand_id
	LEFT JOIN flashlight_specs s ON s.flashlight_id = f.id
	LEFT JOIN latest_price lp ON lp.flashlight_id = f.id
	LEFT JOIN latest_scores los ON los.flashlight_id = f.id
	LEFT JOIN use_case_agg uca ON uca.flashlight_id = f.id
	JOIN selected_profile sp ON TRUE
	LEFT JOIN flashlight_scores fs ON fs.flashlight_id = f.id
		AND fs.profile_id = sp.id
		AND fs.run_id = (SELECT id FROM latest_run)
	LEFT JOIN LATERAL (
		SELECT m.url
		FROM flashlight_media m
		WHERE m.flashlight_id = f.id
		  AND m.media_type = 'image'
		ORDER BY m.sort_order ASC, m.id ASC
		LIMIT 1
	) lm ON TRUE
	LEFT JOIN LATERAL (
		SELECT al.affiliate_url
		FROM affiliate_links al
		WHERE al.flashlight_id = f.id
		  AND al.provider = 'amazon'
		  AND al.region_code = 'US'
		  AND al.is_active = TRUE
		ORDER BY al.is_primary DESC, al.updated_at DESC, al.id DESC
		LIMIT 1
	) la ON TRUE
	WHERE f.is_active = TRUE
	  AND f.id != $2
	  AND lp.in_stock = TRUE
	  AND la.affiliate_url IS NOT NULL
	  AND la.affiliate_url != ''%s%s%s
)
SELECT
	id,
	slug,
	name,
	brand_name,
	score,
	rank_position,
	affiliate_url,
	image_url,
	use_case_tags
FROM ranked_data
ORDER BY %s
LIMIT 1
`, useCaseFilter, specialtyExclusion, lumenFilter, orderClause)

	var (
		alternate           inStockAlternate
		imageURL            sql.NullString
		affiliateURL        sql.NullString
		score               float64
		rankPosition        int
		useCaseTagsJSON     []byte
	)

	// Conditionally pass useCase as $3 only when useCaseFilter is active
	var err error
	if useCaseParam > 0 {
		err = s.db.QueryRowContext(ctx, query, useCase, excludeID, useCase).Scan(
			&alternate.ID,
			&alternate.Slug,
			&alternate.Name,
			&alternate.BrandName,
			&score,
			&rankPosition,
			&affiliateURL,
			&imageURL,
			&useCaseTagsJSON,
		)
	} else {
		err = s.db.QueryRowContext(ctx, query, useCase, excludeID).Scan(
			&alternate.ID,
			&alternate.Slug,
			&alternate.Name,
			&alternate.BrandName,
			&score,
			&rankPosition,
			&affiliateURL,
			&imageURL,
			&useCaseTagsJSON,
		)
	}

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	score = math.Round(score*10) / 10
	alternate.Score = &score
	alternate.RankPosition = &rankPosition
	alternate.AffiliateURL = nullString(affiliateURL)
	alternate.ImageURL = nullString(imageURL)
	alternate.UseCaseTags = decodeJSONStringArray(useCaseTagsJSON)

	return &alternate, nil
}

func (s *Server) findInStockAlternatesForUseCase(ctx context.Context, useCase string, excludeID int64, sourceOverallScore float64, matchClosestScore bool, limit int) ([]inStockAlternate, error) {
	// Same logic as findInStockAlternateForUseCase but returns multiple results
	orderClause := "rank_position ASC"
	if matchClosestScore {
		orderClause = fmt.Sprintf("ABS(overall_score - %f) ASC, score DESC, id ASC", sourceOverallScore)
	}

	useCaseFilter := ""
	useCaseParam := -1
	if useCase != "overall" {
		useCaseFilter = `
	  AND EXISTS (
		SELECT 1
		FROM flashlight_use_cases fuc
		JOIN use_cases uc ON uc.id = fuc.use_case_id
		WHERE fuc.flashlight_id = f.id
		  AND uc.slug = $3
	  )`
		useCaseParam = 3
	}

	specialtyExclusion := ""
	lumenFilter := ""
	if !isSpecialtyUseCase(useCase) {
		specialtyExclusion = `
	  AND NOT EXISTS (
		SELECT 1
		FROM flashlight_use_cases fuc
		JOIN use_cases uc ON uc.id = fuc.use_case_id
		WHERE fuc.flashlight_id = f.id
		  AND uc.slug IN ('penlight', 'keychain', 'toy')
	  )`
		lumenFilter = `
	  AND (s.max_lumens IS NULL OR s.max_lumens >= 100)`
	}

	query := fmt.Sprintf(`
WITH latest_run AS (
	SELECT id
	FROM scoring_runs
	WHERE status = 'completed'
	ORDER BY completed_at DESC NULLS LAST, id DESC
	LIMIT 1
),
selected_profile AS (
	SELECT id, slug
	FROM scoring_profiles
	WHERE slug = $1
	LIMIT 1
),
latest_price AS (
	SELECT DISTINCT ON (p.flashlight_id)
		p.flashlight_id,
		p.price,
		p.in_stock
	FROM flashlight_price_snapshots p
	WHERE p.currency_code = 'USD'
	ORDER BY p.flashlight_id, p.captured_at DESC
),
latest_scores AS (
	SELECT
		fs.flashlight_id,
		MAX(CASE WHEN sp.slug = 'overall' THEN fs.score END) AS overall_score
	FROM flashlight_scores fs
	JOIN scoring_profiles sp ON sp.id = fs.profile_id
	JOIN latest_run lr ON lr.id = fs.run_id
	GROUP BY fs.flashlight_id
),
use_case_agg AS (
	SELECT
		fuc.flashlight_id,
		json_agg(u.slug ORDER BY u.slug) AS use_case_tags
	FROM flashlight_use_cases fuc
	JOIN use_cases u ON u.id = fuc.use_case_id
	GROUP BY fuc.flashlight_id
),
ranked_data AS (
	SELECT
		f.id,
		b.name AS brand_name,
		f.name,
		f.slug,
		COALESCE(fs.score, 0) AS score,
		COALESCE(los.overall_score, 0) AS overall_score,
		lm.url AS image_url,
		la.affiliate_url,
		COALESCE(uca.use_case_tags, '[]'::json) AS use_case_tags,
		ROW_NUMBER() OVER (
			ORDER BY
				CASE WHEN lp.in_stock = FALSE THEN 1 ELSE 0 END ASC,
				COALESCE(fs.score, 0) DESC,
				f.id ASC
		) AS rank_position
	FROM flashlights f
	JOIN brands b ON b.id = f.brand_id
	LEFT JOIN flashlight_specs s ON s.flashlight_id = f.id
	LEFT JOIN latest_price lp ON lp.flashlight_id = f.id
	LEFT JOIN latest_scores los ON los.flashlight_id = f.id
	LEFT JOIN use_case_agg uca ON uca.flashlight_id = f.id
	JOIN selected_profile sp ON TRUE
	LEFT JOIN flashlight_scores fs ON fs.flashlight_id = f.id
		AND fs.profile_id = sp.id
		AND fs.run_id = (SELECT id FROM latest_run)
	LEFT JOIN LATERAL (
		SELECT m.url
		FROM flashlight_media m
		WHERE m.flashlight_id = f.id
		  AND m.media_type = 'image'
		ORDER BY m.sort_order ASC, m.id ASC
		LIMIT 1
	) lm ON TRUE
	LEFT JOIN LATERAL (
		SELECT al.affiliate_url
		FROM affiliate_links al
		WHERE al.flashlight_id = f.id
		  AND al.provider = 'amazon'
		  AND al.region_code = 'US'
		  AND al.is_active = TRUE
		ORDER BY al.is_primary DESC, al.updated_at DESC, al.id DESC
		LIMIT 1
	) la ON TRUE
	WHERE f.is_active = TRUE
	  AND f.id != $2
	  AND lp.in_stock = TRUE
	  AND la.affiliate_url IS NOT NULL
	  AND la.affiliate_url != ''%s%s%s
)
SELECT
	id,
	slug,
	name,
	brand_name,
	score,
	rank_position,
	affiliate_url,
	image_url,
	use_case_tags
FROM ranked_data
ORDER BY %s
LIMIT %d
`, useCaseFilter, specialtyExclusion, lumenFilter, orderClause, limit)

	var rows *sql.Rows
	var err error
	if useCaseParam > 0 {
		rows, err = s.db.QueryContext(ctx, query, useCase, excludeID, useCase)
	} else {
		rows, err = s.db.QueryContext(ctx, query, useCase, excludeID)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var alternates []inStockAlternate
	for rows.Next() {
		var (
			alternate       inStockAlternate
			imageURL        sql.NullString
			affiliateURL    sql.NullString
			score           float64
			rankPosition    int
			useCaseTagsJSON []byte
		)
		if err := rows.Scan(
			&alternate.ID,
			&alternate.Slug,
			&alternate.Name,
			&alternate.BrandName,
			&score,
			&rankPosition,
			&affiliateURL,
			&imageURL,
			&useCaseTagsJSON,
		); err != nil {
			return nil, err
		}

		score = math.Round(score*10) / 10
		alternate.Score = &score
		alternate.RankPosition = &rankPosition
		alternate.AffiliateURL = nullString(affiliateURL)
		alternate.ImageURL = nullString(imageURL)
		alternate.UseCaseTags = decodeJSONStringArray(useCaseTagsJSON)

		alternates = append(alternates, alternate)
	}

	return alternates, rows.Err()
}

func (s *Server) finder(ctx context.Context, filters finderFilters, limit int) ([]finderRanking, error) {
	clauses := []string{
		"f.is_active = TRUE",
		"lp.in_stock = TRUE",
		"la.affiliate_url IS NOT NULL",
		"la.affiliate_url != ''",
	}
	args := make([]any, 0, 5)
	argn := 1

	if filters.Budget != nil {
		clauses = append(clauses, fmt.Sprintf("lp.price <= $%d", argn))
		args = append(args, *filters.Budget)
		argn++
	}
	if filters.USBC != nil {
		clauses = append(clauses, fmt.Sprintf("s.usb_c_rechargeable = $%d", argn))
		args = append(args, *filters.USBC)
		argn++
	}
	if filters.MinThrow != nil {
		clauses = append(clauses, fmt.Sprintf("s.beam_distance_m >= $%d", argn))
		args = append(args, *filters.MinThrow)
		argn++
	}
	where := "WHERE " + strings.Join(clauses, " AND ")

	query := fmt.Sprintf(`
WITH latest_run AS (
	SELECT id
	FROM scoring_runs
	WHERE status = 'completed'
	ORDER BY completed_at DESC NULLS LAST, id DESC
	LIMIT 1
),
latest_price AS (
	SELECT DISTINCT ON (p.flashlight_id)
		p.flashlight_id,
		p.price,
		p.in_stock
	FROM flashlight_price_snapshots p
	WHERE p.currency_code = 'USD'
	ORDER BY p.flashlight_id, p.captured_at DESC
),
latest_affiliate AS (
	SELECT DISTINCT ON (a.flashlight_id)
		a.flashlight_id,
		a.affiliate_url
	FROM affiliate_links a
	WHERE a.provider = 'amazon'
	  AND a.region_code = 'US'
	  AND a.is_active = TRUE
	ORDER BY a.flashlight_id, a.is_primary DESC, a.updated_at DESC, a.id DESC
),
latest_scores AS (
	SELECT
		fs.flashlight_id,
		MAX(CASE WHEN sp.slug = 'tactical' THEN fs.score END) AS tactical_score,
		MAX(CASE WHEN sp.slug = 'throw' THEN fs.score END) AS throw_score,
		MAX(CASE WHEN sp.slug = 'value' THEN fs.score END) AS value_score
	FROM flashlight_scores fs
	JOIN scoring_profiles sp ON sp.id = fs.profile_id
	JOIN latest_run lr ON lr.id = fs.run_id
	GROUP BY fs.flashlight_id
)
SELECT
	f.id,
	b.name,
	f.name,
	la.affiliate_url,
	lp.price,
	s.beam_distance_m,
	ls.tactical_score,
	ls.throw_score,
	ls.value_score,
	(
		COALESCE(ls.tactical_score, 0) * 0.50 +
		COALESCE(ls.throw_score, 0) * 0.30 +
		COALESCE(ls.value_score, 0) * 0.20
	) AS finder_score
FROM flashlights f
JOIN brands b ON b.id = f.brand_id
LEFT JOIN flashlight_specs s ON s.flashlight_id = f.id
LEFT JOIN latest_price lp ON lp.flashlight_id = f.id
LEFT JOIN latest_affiliate la ON la.flashlight_id = f.id
LEFT JOIN latest_scores ls ON ls.flashlight_id = f.id
%s
ORDER BY finder_score DESC, f.id ASC
LIMIT %d
`, where, limit)

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]finderRanking, 0, limit)
	for rows.Next() {
		var (
			item                          finderRanking
			amazonURL                     sql.NullString
			price, tactical, throw, value sql.NullFloat64
			beam                          sql.NullInt64
		)
		if err := rows.Scan(
			&item.FlashlightID,
			&item.Brand,
			&item.Name,
			&amazonURL,
			&price,
			&beam,
			&tactical,
			&throw,
			&value,
			&item.FinderScore,
		); err != nil {
			return nil, err
		}
		item.AmazonURL = nullString(amazonURL)
		item.PriceUSD = nullFloat(price)
		item.BeamDistanceM = nullInt(beam)
		item.TacticalScore = nullFloat(tactical)
		item.ThrowScore = nullFloat(throw)
		item.ValueScore = nullFloat(value)
		out = append(out, item)
	}
	return out, rows.Err()
}

type intelligenceCandidate struct {
	ID               int64
	Brand            string
	Name             string
	Category         string
	ImageURL         *string
	AmazonURL        *string
	PriceUSD         *float64
	MaxLumens        *int64
	MaxCandela       *int64
	BeamDistanceM    *int64
	RuntimeHighMin   *int64
	RuntimeMediumMin *int64
	WeightG          *float64
	LengthMM         *float64
	Waterproof       *string
	BatteryType      *string
	TacticalScore    *float64
	EDCScore         *float64
	ValueScore       *float64
	ThrowScore       *float64
	FloodScore       *float64
}

func (s *Server) createIntelligenceRun(ctx context.Context, req intelligenceRunRequest) (intelligenceRunResponse, error) {
	candidates, err := s.intelligenceCandidates(ctx)
	if err != nil {
		return intelligenceRunResponse{}, err
	}
	ranked := rankIntelligence(candidates, req)
	top := ranked
	if len(top) > 5 {
		top = top[:5]
	}

	resultsJSON, err := json.Marshal(top)
	if err != nil {
		return intelligenceRunResponse{}, err
	}

	const q = `
INSERT INTO intelligence_runs (
	intended_use, budget_usd, battery_preference, size_constraint, algorithm_version, top_results
)
VALUES ($1, $2, $3, $4, 'v1', $5::jsonb)
RETURNING id, created_at
`
	var (
		runID     int64
		createdAt time.Time
	)
	if err := s.db.QueryRowContext(
		ctx,
		q,
		req.IntendedUse,
		req.BudgetUSD,
		req.BatteryPreference,
		req.SizeConstraint,
		string(resultsJSON),
	).Scan(&runID, &createdAt); err != nil {
		return intelligenceRunResponse{}, err
	}

	return intelligenceRunResponse{
		RunID:             runID,
		CreatedAt:         createdAt.UTC().Format(time.RFC3339),
		IntendedUse:       req.IntendedUse,
		BudgetUSD:         req.BudgetUSD,
		BatteryPreference: req.BatteryPreference,
		SizeConstraint:    req.SizeConstraint,
		AlgorithmVersion:  "v1",
		TopResults:        top,
	}, nil
}

func (s *Server) intelligenceRecommendations(ctx context.Context, req intelligenceRunRequest) (intelligenceResponse, error) {
	candidates, err := s.intelligenceCandidates(ctx)
	if err != nil {
		return intelligenceResponse{}, err
	}
	ranked := rankIntelligence(candidates, req)
	top := ranked
	if len(top) > 20 {
		top = top[:20]
	}

	return intelligenceResponse{
		IntendedUse:       req.IntendedUse,
		BudgetUSD:         req.BudgetUSD,
		BatteryPreference: req.BatteryPreference,
		SizeConstraint:    req.SizeConstraint,
		AlgorithmVersion:  "v1",
		TopResults:        top,
	}, nil
}

func (s *Server) getIntelligenceRunByID(ctx context.Context, id int64) (intelligenceRunResponse, error) {
	const q = `
SELECT
	id,
	created_at,
	intended_use,
	budget_usd,
	battery_preference,
	size_constraint,
	algorithm_version,
	top_results
FROM intelligence_runs
WHERE id = $1
`
	var (
		resp          intelligenceRunResponse
		createdAt     time.Time
		topResultsRaw []byte
	)
	if err := s.db.QueryRowContext(ctx, q, id).Scan(
		&resp.RunID,
		&createdAt,
		&resp.IntendedUse,
		&resp.BudgetUSD,
		&resp.BatteryPreference,
		&resp.SizeConstraint,
		&resp.AlgorithmVersion,
		&topResultsRaw,
	); err != nil {
		return intelligenceRunResponse{}, err
	}
	resp.CreatedAt = createdAt.UTC().Format(time.RFC3339)
	if err := json.Unmarshal(topResultsRaw, &resp.TopResults); err != nil {
		resp.TopResults = []intelligenceRunResult{}
	}
	return resp, nil
}

func (s *Server) intelligenceCandidates(ctx context.Context) ([]intelligenceCandidate, error) {
	const q = `
WITH latest_run AS (
	SELECT id
	FROM scoring_runs
	WHERE status = 'completed'
	ORDER BY completed_at DESC NULLS LAST, id DESC
	LIMIT 1
),
latest_price AS (
	SELECT DISTINCT ON (p.flashlight_id)
		p.flashlight_id,
		p.price
	FROM flashlight_price_snapshots p
	WHERE p.currency_code = 'USD'
	ORDER BY p.flashlight_id, p.captured_at DESC
),
latest_affiliate AS (
	SELECT DISTINCT ON (a.flashlight_id)
		a.flashlight_id,
		a.affiliate_url
	FROM affiliate_links a
	WHERE a.provider = 'amazon'
	  AND a.region_code = 'US'
	  AND a.is_active = TRUE
	ORDER BY a.flashlight_id, a.is_primary DESC, a.updated_at DESC, a.id DESC
),
latest_media AS (
	SELECT DISTINCT ON (m.flashlight_id)
		m.flashlight_id,
		m.url
	FROM flashlight_media m
	WHERE m.media_type = 'image'
	ORDER BY m.flashlight_id, m.sort_order ASC, m.id ASC
),
latest_scores AS (
	SELECT
		fs.flashlight_id,
		MAX(CASE WHEN sp.slug = 'tactical' THEN fs.score END) AS tactical_score,
		MAX(CASE WHEN sp.slug = 'edc' THEN fs.score END) AS edc_score,
		MAX(CASE WHEN sp.slug = 'value' THEN fs.score END) AS value_score,
		MAX(CASE WHEN sp.slug = 'throw' THEN fs.score END) AS throw_score,
		MAX(CASE WHEN sp.slug = 'flood' THEN fs.score END) AS flood_score
	FROM flashlight_scores fs
	JOIN scoring_profiles sp ON sp.id = fs.profile_id
	JOIN latest_run lr ON lr.id = fs.run_id
	GROUP BY fs.flashlight_id
),
battery_choice AS (
	SELECT
		fbc.flashlight_id,
		MIN(bt.code) AS battery_code
	FROM flashlight_battery_compatibility fbc
	JOIN battery_types bt ON bt.id = fbc.battery_type_id
	GROUP BY fbc.flashlight_id
)
SELECT
	f.id,
	b.name,
	f.name,
	COALESCE(uc.slug, 'general') AS category,
	lm.url,
	la.affiliate_url,
	lp.price,
	s.max_lumens,
	s.max_candela,
	s.beam_distance_m,
	s.runtime_high_min,
	s.runtime_medium_min,
	s.weight_g,
	s.length_mm,
	s.waterproof_rating,
	bc.battery_code,
	ls.tactical_score,
	ls.edc_score,
	ls.value_score,
	ls.throw_score,
	ls.flood_score
FROM flashlights f
JOIN brands b ON b.id = f.brand_id
LEFT JOIN flashlight_specs s ON s.flashlight_id = f.id
LEFT JOIN latest_price lp ON lp.flashlight_id = f.id
LEFT JOIN latest_affiliate la ON la.flashlight_id = f.id
LEFT JOIN latest_media lm ON lm.flashlight_id = f.id
LEFT JOIN latest_scores ls ON ls.flashlight_id = f.id
LEFT JOIN battery_choice bc ON bc.flashlight_id = f.id
LEFT JOIN LATERAL (
	SELECT u.slug
	FROM flashlight_use_cases fuc
	JOIN use_cases u ON u.id = fuc.use_case_id
	WHERE fuc.flashlight_id = f.id
	ORDER BY fuc.confidence DESC, u.slug ASC
	LIMIT 1
) uc ON TRUE
WHERE f.is_active = TRUE
`
	rows, err := s.db.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]intelligenceCandidate, 0, 32)
	for rows.Next() {
		var (
			item                                                             intelligenceCandidate
			imageURL, amazonURL, waterproof, batteryCode                     sql.NullString
			price, weight, lengthMM, tactical, edc, value, throwScore, flood sql.NullFloat64
			maxLumens, maxCandela, beam, runtimeHigh, runtimeMedium          sql.NullInt64
		)
		if err := rows.Scan(
			&item.ID,
			&item.Brand,
			&item.Name,
			&item.Category,
			&imageURL,
			&amazonURL,
			&price,
			&maxLumens,
			&maxCandela,
			&beam,
			&runtimeHigh,
			&runtimeMedium,
			&weight,
			&lengthMM,
			&waterproof,
			&batteryCode,
			&tactical,
			&edc,
			&value,
			&throwScore,
			&flood,
		); err != nil {
			return nil, err
		}
		item.ImageURL = nullString(imageURL)
		item.AmazonURL = nullString(amazonURL)
		item.PriceUSD = nullFloat(price)
		item.MaxLumens = nullInt(maxLumens)
		item.MaxCandela = nullInt(maxCandela)
		item.BeamDistanceM = nullInt(beam)
		item.RuntimeHighMin = nullInt(runtimeHigh)
		item.RuntimeMediumMin = nullInt(runtimeMedium)
		item.WeightG = nullFloat(weight)
		item.LengthMM = nullFloat(lengthMM)
		item.Waterproof = nullString(waterproof)
		item.BatteryType = nullString(batteryCode)
		item.TacticalScore = nullFloat(tactical)
		item.EDCScore = nullFloat(edc)
		item.ValueScore = nullFloat(value)
		item.ThrowScore = nullFloat(throwScore)
		item.FloodScore = nullFloat(flood)
		out = append(out, item)
	}
	return out, rows.Err()
}

func rankIntelligence(candidates []intelligenceCandidate, req intelligenceRunRequest) []intelligenceRunResult {
	out := make([]intelligenceRunResult, 0, len(candidates))
	for _, c := range candidates {
		use := intelligenceUseCaseScore(c, req.IntendedUse)
		budget := intelligenceBudgetScore(c, req.BudgetUSD)
		battery := intelligenceBatteryScore(c, req.BatteryPreference)
		size := intelligenceSizeScore(c, req.SizeConstraint)
		total := use*0.55 + budget*0.2 + battery*0.15 + size*0.1
		out = append(out, intelligenceRunResult{
			ModelID:           c.ID,
			Brand:             c.Brand,
			Name:              c.Name,
			Category:          c.Category,
			ImageURL:          c.ImageURL,
			AmazonURL:         c.AmazonURL,
			PriceUSD:          c.PriceUSD,
			MaxLumens:         c.MaxLumens,
			MaxCandela:        c.MaxCandela,
			BeamDistanceM:     c.BeamDistanceM,
			RuntimeHighMin:    c.RuntimeHighMin,
			RuntimeMediumMin:  c.RuntimeMediumMin,
			WeightG:           c.WeightG,
			LengthMM:          c.LengthMM,
			WaterproofRating:  c.Waterproof,
			BatteryType:       c.BatteryType,
			OverallScore:      round1(total),
			UseCaseScore:      round1(use),
			BudgetScore:       round1(budget),
			BatteryMatchScore: round1(battery),
			SizeFitScore:      round1(size),
			TacticalScore:     c.TacticalScore,
			EDCScore:          c.EDCScore,
			ValueScore:        c.ValueScore,
			ThrowScore:        c.ThrowScore,
			FloodScore:        c.FloodScore,
		})
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].OverallScore > out[j].OverallScore
	})
	return out
}

func intelligenceUseCaseScore(c intelligenceCandidate, use string) float64 {
	tactical := valOr(c.TacticalScore, 0)
	edc := valOr(c.EDCScore, 0)
	value := valOr(c.ValueScore, 0)
	throwScore := valOr(c.ThrowScore, 0)
	flood := valOr(c.FloodScore, 0)
	switch use {
	case "any":
		best := math.Max(tactical, math.Max(edc, math.Max(value, math.Max(throwScore, flood))))
		avg := (tactical + edc + value + throwScore + flood) / 5
		return best*0.6 + avg*0.4
	case "tactical", "weapon-mount":
		return tactical*0.65 + throwScore*0.35
	case "camping":
		return flood*0.5 + value*0.3 + edc*0.2
	case "search-rescue":
		return throwScore*0.5 + tactical*0.3 + flood*0.2
	case "survival":
		return tactical*0.5 + flood*0.3 + value*0.2
	case "diving":
		return tactical*0.4 + flood*0.4 + value*0.2
	case "keychain", "edc":
		return edc
	default:
		return edc
	}
}

func intelligenceBudgetScore(c intelligenceCandidate, budget float64) float64 {
	price := valOr(c.PriceUSD, 999999)
	if price <= budget {
		headroom := (budget - price) / math.Max(budget, 1)
		return math.Min(100, 88+headroom*12)
	}
	over := (price - budget) / math.Max(budget, 1)
	return math.Max(0, 90-over*140)
}

func intelligenceBatteryScore(c intelligenceCandidate, pref string) float64 {
	if pref == "any" {
		return 80
	}
	b := strings.ToLower(strings.TrimSpace(valOrString(c.BatteryType, "")))
	if strings.Contains(b, pref) {
		return 100
	}
	return 15
}

func intelligenceSizeScore(c intelligenceCandidate, size string) float64 {
	if size == "any" {
		return 80
	}
	length := valOr(c.LengthMM, 9999)
	weight := valOr(c.WeightG, 9999)
	switch size {
	case "pocket":
		if length <= 115 && weight <= 100 {
			return 100
		}
		if length <= 125 && weight <= 130 {
			return 70
		}
		return 20
	case "compact":
		if length <= 130 && weight <= 150 {
			return 100
		}
		if length <= 145 && weight <= 180 {
			return 75
		}
		return 40
	case "full-size":
		if length >= 130 {
			return 100
		}
		return 60
	default:
		return 80
	}
}

func valOr(v *float64, fallback float64) float64 {
	if v == nil {
		return fallback
	}
	return *v
}

func valOrString(v *string, fallback string) string {
	if v == nil {
		return fallback
	}
	return *v
}

func (s *Server) listBrands(ctx context.Context) ([]string, error) {
	query := `
SELECT DISTINCT b.name
FROM brands b
JOIN flashlights f ON f.brand_id = b.id
WHERE f.is_active = TRUE
ORDER BY b.name ASC
`
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var brands []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		brands = append(brands, name)
	}
	return brands, rows.Err()
}

func (s *Server) listBrandsDetailed(ctx context.Context) ([]brandSummary, error) {
	query := `
SELECT b.name, b.slug, b.country_code, b.website_url, COUNT(f.id) AS product_count
FROM brands b
JOIN flashlights f ON f.brand_id = b.id AND f.is_active = TRUE
GROUP BY b.id, b.name, b.slug, b.country_code, b.website_url
ORDER BY b.name ASC
`
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var brands []brandSummary
	for rows.Next() {
		var b brandSummary
		var cc, wu sql.NullString
		if err := rows.Scan(&b.Name, &b.Slug, &cc, &wu, &b.ProductCount); err != nil {
			return nil, err
		}
		b.CountryCode = nullString(cc)
		b.WebsiteURL = nullString(wu)
		brands = append(brands, b)
	}
	return brands, rows.Err()
}

func (s *Server) getBrandBySlug(ctx context.Context, slug string) (*brandDetail, error) {
	bq := `
SELECT b.id, b.name, b.slug, b.country_code, b.website_url
FROM brands b
WHERE b.slug = $1
`
	var brandID int64
	var bd brandDetail
	var cc, wu sql.NullString
	err := s.db.QueryRowContext(ctx, bq, slug).Scan(&brandID, &bd.Name, &bd.Slug, &cc, &wu)
	if err != nil {
		return nil, err
	}
	bd.CountryCode = nullString(cc)
	bd.WebsiteURL = nullString(wu)

	products, _, err := s.listFlashlights(ctx, flashlightFilters{
		Brand:    bd.Name,
		SortBy:   "overall_score",
		Order:    "desc",
		Page:     1,
		PageSize: 200,
	})
	if err != nil {
		return nil, err
	}
	bd.Products = products
	bd.ProductCount = len(products)
	return &bd, nil
}

func round1(v float64) float64 {
	return math.Round(v*10) / 10
}

func (s *Server) getAllSlugs(ctx context.Context) ([]slugItem, error) {
	query := `
WITH latest_run AS (
	SELECT id
	FROM scoring_runs
	WHERE status = 'completed'
	ORDER BY completed_at DESC NULLS LAST, id DESC
	LIMIT 1
)
SELECT 
	f.id,
	f.slug,
	MAX(CASE WHEN sp.slug = 'overall' THEN fs.score END) AS overall_score,
	MAX(CASE WHEN sp.slug = 'tactical' THEN fs.score END) AS tactical_score,
	MAX(CASE WHEN sp.slug = 'edc' THEN fs.score END) AS edc_score,
	MAX(CASE WHEN sp.slug = 'value' THEN fs.score END) AS value_score,
	MAX(CASE WHEN sp.slug = 'throw' THEN fs.score END) AS throw_score,
	MAX(CASE WHEN sp.slug = 'flood' THEN fs.score END) AS flood_score
FROM flashlights f
LEFT JOIN flashlight_scores fs ON fs.flashlight_id = f.id AND fs.run_id = (SELECT id FROM latest_run)
LEFT JOIN scoring_profiles sp ON sp.id = fs.profile_id
WHERE f.is_active = TRUE
GROUP BY f.id, f.slug
ORDER BY f.id ASC
`

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	slugs := make([]slugItem, 0)
	for rows.Next() {
		var item slugItem
		var overall, tactical, edc, value, throw, flood sql.NullFloat64
		if err := rows.Scan(
			&item.ID,
			&item.Slug,
			&overall,
			&tactical,
			&edc,
			&value,
			&throw,
			&flood,
		); err != nil {
			return nil, err
		}
		if overall.Valid {
			item.OverallScore = &overall.Float64
		}
		if tactical.Valid {
			item.TacticalScore = &tactical.Float64
		}
		if edc.Valid {
			item.EDCScore = &edc.Float64
		}
		if value.Valid {
			item.ValueScore = &value.Float64
		}
		if throw.Valid {
			item.ThrowScore = &throw.Float64
		}
		if flood.Valid {
			item.FloodScore = &flood.Float64
		}
		slugs = append(slugs, item)
	}

	return slugs, rows.Err()
}

func buildFlashlightWhere(f flashlightFilters) (string, []any) {
	clauses := []string{"f.is_active = TRUE"}
	args := make([]any, 0, 6)
	argn := 1

	if f.BatteryType != "" {
		raw := strings.Split(f.BatteryType, ",")
		var parts []string
		for _, code := range raw {
			c := strings.ToUpper(strings.TrimSpace(code))
			if c == "" {
				continue
			}
			parts = append(parts, fmt.Sprintf(`
EXISTS (
	SELECT 1
	FROM flashlight_battery_compatibility fbc
	JOIN battery_types bt ON bt.id = fbc.battery_type_id
	WHERE fbc.flashlight_id = f.id
	  AND bt.code = $%d
)`, argn))
			args = append(args, c)
			argn++
		}
		if len(parts) > 0 {
			clauses = append(clauses, "("+strings.Join(parts, " OR ")+")")
		}
	}

	if f.MinPrice != nil {
		clauses = append(clauses, fmt.Sprintf("lp.price >= $%d", argn))
		args = append(args, *f.MinPrice)
		argn++
	}
	if f.MaxPrice != nil {
		clauses = append(clauses, fmt.Sprintf("lp.price <= $%d", argn))
		args = append(args, *f.MaxPrice)
		argn++
	}
	if f.IPRating != "" {
		clauses = append(clauses, fmt.Sprintf("s.waterproof_rating = $%d", argn))
		args = append(args, strings.ToUpper(f.IPRating))
		argn++
	}
	if f.Brand != "" {
		brands := strings.Split(f.Brand, ",")
		placeholders := make([]string, len(brands))
		for i, br := range brands {
			placeholders[i] = fmt.Sprintf("LOWER($%d)", argn)
			args = append(args, strings.TrimSpace(br))
			argn++
		}
		clauses = append(clauses, fmt.Sprintf("LOWER(b.name) IN (%s)", strings.Join(placeholders, ",")))
	}
	if f.UseCase != "" {
		clauses = append(clauses, fmt.Sprintf(`EXISTS (
	SELECT 1
	FROM flashlight_use_cases fuc
	JOIN use_cases u ON u.id = fuc.use_case_id
	WHERE fuc.flashlight_id = f.id
	  AND u.slug = $%d
)`, argn))
		args = append(args, strings.ToLower(f.UseCase))
		argn++
	}
	if f.MinLumens != nil {
		clauses = append(clauses, fmt.Sprintf("s.max_lumens >= $%d", argn))
		args = append(args, *f.MinLumens)
		argn++
	}
	if f.MaxLumens != nil {
		clauses = append(clauses, fmt.Sprintf("s.max_lumens <= $%d", argn))
		args = append(args, *f.MaxLumens)
		argn++
	}
	if f.MinThrow != nil {
		clauses = append(clauses, fmt.Sprintf("s.beam_distance_m >= $%d", argn))
		args = append(args, *f.MinThrow)
		argn++
	}
	if f.MaxThrow != nil {
		clauses = append(clauses, fmt.Sprintf("s.beam_distance_m <= $%d", argn))
		args = append(args, *f.MaxThrow)
		argn++
	}
	if q := normalizeSearchQuery(f.Query); q != "" {
		pattern := "%" + q + "%"
		clauses = append(clauses, fmt.Sprintf(`(
	f.name ILIKE $%d OR
	b.name ILIKE $%d OR
	b.slug ILIKE $%d OR
	f.slug ILIKE $%d OR
	COALESCE(f.model_code, '') ILIKE $%d OR
	COALESCE(f.description, '') ILIKE $%d OR
	EXISTS (
		SELECT 1
		FROM flashlight_use_cases fuc
		JOIN use_cases u ON u.id = fuc.use_case_id
		WHERE fuc.flashlight_id = f.id
		  AND (
			u.name ILIKE $%d OR
			u.slug ILIKE $%d OR
			REPLACE(u.slug, '-', ' ') ILIKE $%d
		  )
	)
)`, argn, argn, argn, argn, argn, argn, argn, argn, argn))
		args = append(args, pattern)
		argn++
	}

	return "WHERE " + strings.Join(clauses, " AND "), args
}

// normalizeSearchQuery trims, collapses whitespace, and caps length so
// ILIKE patterns stay bounded for the small catalog.
func normalizeSearchQuery(raw string) string {
	q := strings.Join(strings.Fields(strings.TrimSpace(raw)), " ")
	if q == "" {
		return ""
	}
	const maxLen = 80
	if len(q) > maxLen {
		q = q[:maxLen]
	}
	return q
}

func sortColumn(sortBy string) string {
	switch strings.ToLower(strings.TrimSpace(sortBy)) {
	case "price":
		return "lp.price"
	case "max_lumens":
		return "s.max_lumens"
	case "max_candela":
		return "s.max_candela"
	case "runtime_high_min":
		return "s.runtime_high_min"
	case "overall_score":
		return "ls.overall_score"
	case "tactical_score":
		return "ls.tactical_score"
	case "edc_score":
		return "ls.edc_score"
	case "value_score":
		return "ls.value_score"
	case "throw_score":
		return "ls.throw_score"
	case "flood_score":
		return "ls.flood_score"
	default:
		return "ls.overall_score"
	}
}

func makePlaceholders(start, count int) string {
	parts := make([]string, 0, count)
	for i := 0; i < count; i++ {
		parts = append(parts, "$"+strconv.Itoa(start+i))
	}
	return strings.Join(parts, ",")
}

func nullInt(v sql.NullInt64) *int64 {
	if !v.Valid {
		return nil
	}
	out := v.Int64
	return &out
}

func nullFloat(v sql.NullFloat64) *float64 {
	if !v.Valid {
		return nil
	}
	out := v.Float64
	return &out
}

func nullString(v sql.NullString) *string {
	if !v.Valid {
		return nil
	}
	out := v.String
	return &out
}

func nullBool(v sql.NullBool) *bool {
	if !v.Valid {
		return nil
	}
	out := v.Bool
	return &out
}

func nullTimeString(v sql.NullTime) *string {
	if !v.Valid {
		return nil
	}
	out := v.Time.UTC().Format(time.RFC3339)
	return &out
}

func decodeJSONStringArray(raw []byte) []string {
	if len(raw) == 0 {
		return []string{}
	}
	var out []string
	if err := json.Unmarshal(raw, &out); err != nil {
		return []string{}
	}
	return out
}

func decodeModesJSON(raw []byte) []flashlightMode {
	if len(raw) == 0 {
		return []flashlightMode{}
	}
	var out []flashlightMode
	if err := json.Unmarshal(raw, &out); err != nil {
		return []flashlightMode{}
	}
	return out
}

func decodeMetricBreakdown(raw []byte) *metricBreakdown {
	if len(raw) == 0 || string(raw) == "{}" || string(raw) == "null" {
		return nil
	}
	var out metricBreakdown
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil
	}
	if len(out.Raw) == 0 && len(out.Normalized) == 0 && len(out.Weighted) == 0 {
		return nil
	}
	return &out
}

func switchHas(s *string, needle string) *bool {
	if s == nil {
		return nil
	}
	v := strings.ToLower(strings.TrimSpace(*s))
	out := strings.Contains(v, needle)
	return &out
}
