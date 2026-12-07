-- Migration: Update ASINs from Rainforest re-match (December 2026)
-- Updates 45 products with new Amazon listings, removes invalid links,
-- and adds successor notes for products sold under new versions.
-- Idempotent: safe to run multiple times.

BEGIN;

-- Update ASINs where new listings were found via Rainforest re-match
-- Format: (slug, old_asin, new_asin)

-- acebeam-e75: B0CC1K16SW -> B0HN2V6B67
UPDATE affiliate_links al
SET asin = 'B0HN2V6B67',
    affiliate_url = 'https://www.amazon.com/dp/B0HN2V6B67?tag=flashlightrat-20',
    updated_at = NOW()
FROM flashlights f
WHERE f.id = al.flashlight_id
  AND f.slug = 'acebeam-e75'
  AND al.provider = 'amazon'
  AND al.region_code = 'US'
  AND al.asin = 'B0CC1K16SW';

-- acebeam-h16: B0CBJZD41Y -> B0BX974NYJ
UPDATE affiliate_links al
SET asin = 'B0BX974NYJ',
    affiliate_url = 'https://www.amazon.com/dp/B0BX974NYJ?tag=flashlightrat-20',
    updated_at = NOW()
FROM flashlights f
WHERE f.id = al.flashlight_id
  AND f.slug = 'acebeam-h16'
  AND al.provider = 'amazon'
  AND al.region_code = 'US'
  AND al.asin = 'B0CBJZD41Y';

-- acebeam-l16-2: B0DD9HSY18 -> B0HN5X3GMX
UPDATE affiliate_links al
SET asin = 'B0HN5X3GMX',
    affiliate_url = 'https://www.amazon.com/dp/B0HN5X3GMX?tag=flashlightrat-20',
    updated_at = NOW()
FROM flashlights f
WHERE f.id = al.flashlight_id
  AND f.slug = 'acebeam-l16-2'
  AND al.provider = 'amazon'
  AND al.region_code = 'US'
  AND al.asin = 'B0DD9HSY18';

-- acebeam-l19-2: B0CW26F7TX -> B0H7NW52PX
UPDATE affiliate_links al
SET asin = 'B0H7NW52PX',
    affiliate_url = 'https://www.amazon.com/dp/B0H7NW52PX?tag=flashlightrat-20',
    updated_at = NOW()
FROM flashlights f
WHERE f.id = al.flashlight_id
  AND f.slug = 'acebeam-l19-2'
  AND al.provider = 'amazon'
  AND al.region_code = 'US'
  AND al.asin = 'B0CW26F7TX';

-- aplos-ap20: B0BBTKFDP3 -> B0HHHQNSZ5
UPDATE affiliate_links al
SET asin = 'B0HHHQNSZ5',
    affiliate_url = 'https://www.amazon.com/dp/B0HHHQNSZ5?tag=flashlightrat-20',
    updated_at = NOW()
FROM flashlights f
WHERE f.id = al.flashlight_id
  AND f.slug = 'aplos-ap20'
  AND al.provider = 'amazon'
  AND al.region_code = 'US'
  AND al.asin = 'B0BBTKFDP3';

-- armytek-prime-c2-pro-max: B0CL12PC5N -> B0CYX7JC13
UPDATE affiliate_links al
SET asin = 'B0CYX7JC13',
    affiliate_url = 'https://www.amazon.com/dp/B0CYX7JC13?tag=flashlightrat-20',
    updated_at = NOW()
FROM flashlights f
WHERE f.id = al.flashlight_id
  AND f.slug = 'armytek-prime-c2-pro-max'
  AND al.provider = 'amazon'
  AND al.region_code = 'US'
  AND al.asin = 'B0CL12PC5N';

-- elzetta-bravo: B09MMMXFY6 -> B092MXS4B6
UPDATE affiliate_links al
SET asin = 'B092MXS4B6',
    affiliate_url = 'https://www.amazon.com/dp/B092MXS4B6?tag=flashlightrat-20',
    updated_at = NOW()
FROM flashlights f
WHERE f.id = al.flashlight_id
  AND f.slug = 'elzetta-bravo'
  AND al.provider = 'amazon'
  AND al.region_code = 'US'
  AND al.asin = 'B09MMMXFY6';

-- energizer-auto-on: B08WCHXYLP -> B0DM9SJGBH
UPDATE affiliate_links al
SET asin = 'B0DM9SJGBH',
    affiliate_url = 'https://www.amazon.com/dp/B0DM9SJGBH?tag=flashlightrat-20',
    updated_at = NOW()
FROM flashlights f
WHERE f.id = al.flashlight_id
  AND f.slug = 'energizer-auto-on'
  AND al.provider = 'amazon'
  AND al.region_code = 'US'
  AND al.asin = 'B08WCHXYLP';

-- fenix-e35r: B0BW4WNN9K -> B0H7F5C6T8
UPDATE affiliate_links al
SET asin = 'B0H7F5C6T8',
    affiliate_url = 'https://www.amazon.com/dp/B0H7F5C6T8?tag=flashlightrat-20',
    updated_at = NOW()
FROM flashlights f
WHERE f.id = al.flashlight_id
  AND f.slug = 'fenix-e35r'
  AND al.provider = 'amazon'
  AND al.region_code = 'US'
  AND al.asin = 'B0BW4WNN9K';

-- fenix-hm70r: B09FV6413D -> B0H7FK6YZJ
UPDATE affiliate_links al
SET asin = 'B0H7FK6YZJ',
    affiliate_url = 'https://www.amazon.com/dp/B0H7FK6YZJ?tag=flashlightrat-20',
    updated_at = NOW()
FROM flashlights f
WHERE f.id = al.flashlight_id
  AND f.slug = 'fenix-hm70r'
  AND al.provider = 'amazon'
  AND al.region_code = 'US'
  AND al.asin = 'B09FV6413D';

-- fenix-hm71r: B0BZTKN7JW -> B0C1P2XLGH
UPDATE affiliate_links al
SET asin = 'B0C1P2XLGH',
    affiliate_url = 'https://www.amazon.com/dp/B0C1P2XLGH?tag=flashlightrat-20',
    updated_at = NOW()
FROM flashlights f
WHERE f.id = al.flashlight_id
  AND f.slug = 'fenix-hm71r'
  AND al.provider = 'amazon'
  AND al.region_code = 'US'
  AND al.asin = 'B0BZTKN7JW';

-- fenix-ld30r: B0CL57DZ91 -> B0H8596GSB
UPDATE affiliate_links al
SET asin = 'B0H8596GSB',
    affiliate_url = 'https://www.amazon.com/dp/B0H8596GSB?tag=flashlightrat-20',
    updated_at = NOW()
FROM flashlights f
WHERE f.id = al.flashlight_id
  AND f.slug = 'fenix-ld30r'
  AND al.provider = 'amazon'
  AND al.region_code = 'US'
  AND al.asin = 'B0CL57DZ91';

-- fenix-pd35-v3: B09CSDLSWW -> B09CSDLSWW (same ASIN, was mis-flagged)
-- No change needed - just documenting

-- fenix-pd36r-pro: B0BGMZ4YNC -> B0H7DDGK7V
UPDATE affiliate_links al
SET asin = 'B0H7DDGK7V',
    affiliate_url = 'https://www.amazon.com/dp/B0H7DDGK7V?tag=flashlightrat-20',
    updated_at = NOW()
FROM flashlights f
WHERE f.id = al.flashlight_id
  AND f.slug = 'fenix-pd36r-pro'
  AND al.provider = 'amazon'
  AND al.region_code = 'US'
  AND al.asin = 'B0BGMZ4YNC';

-- fenix-pd40r-v3: B0C82NSYVG -> B0H6R5PYBT
UPDATE affiliate_links al
SET asin = 'B0H6R5PYBT',
    affiliate_url = 'https://www.amazon.com/dp/B0H6R5PYBT?tag=flashlightrat-20',
    updated_at = NOW()
FROM flashlights f
WHERE f.id = al.flashlight_id
  AND f.slug = 'fenix-pd40r-v3'
  AND al.provider = 'amazon'
  AND al.region_code = 'US'
  AND al.asin = 'B0C82NSYVG';

-- fenix-tk16-v2: B08V8H75Q7 -> B0H6RD5WVL
UPDATE affiliate_links al
SET asin = 'B0H6RD5WVL',
    affiliate_url = 'https://www.amazon.com/dp/B0H6RD5WVL?tag=flashlightrat-20',
    updated_at = NOW()
FROM flashlights f
WHERE f.id = al.flashlight_id
  AND f.slug = 'fenix-tk16-v2'
  AND al.provider = 'amazon'
  AND al.region_code = 'US'
  AND al.asin = 'B08V8H75Q7';

-- imalent-ld70: B0CDGG85FR -> B08PF7PQ5R
UPDATE affiliate_links al
SET asin = 'B08PF7PQ5R',
    affiliate_url = 'https://www.amazon.com/dp/B08PF7PQ5R?tag=flashlightrat-20',
    updated_at = NOW()
FROM flashlights f
WHERE f.id = al.flashlight_id
  AND f.slug = 'imalent-ld70'
  AND al.provider = 'amazon'
  AND al.region_code = 'US'
  AND al.asin = 'B0CDGG85FR';

-- jetbeam-e26: B0F4KQ4M2G -> B0GY42C1L6
UPDATE affiliate_links al
SET asin = 'B0GY42C1L6',
    affiliate_url = 'https://www.amazon.com/dp/B0GY42C1L6?tag=flashlightrat-20',
    updated_at = NOW()
FROM flashlights f
WHERE f.id = al.flashlight_id
  AND f.slug = 'jetbeam-e26'
  AND al.provider = 'amazon'
  AND al.region_code = 'US'
  AND al.asin = 'B0F4KQ4M2G';

-- jetbeam-rrt0-pro: B0FPMDS99K -> B0FPMBFCLS
UPDATE affiliate_links al
SET asin = 'B0FPMBFCLS',
    affiliate_url = 'https://www.amazon.com/dp/B0FPMBFCLS?tag=flashlightrat-20',
    updated_at = NOW()
FROM flashlights f
WHERE f.id = al.flashlight_id
  AND f.slug = 'jetbeam-rrt0-pro'
  AND al.provider = 'amazon'
  AND al.region_code = 'US'
  AND al.asin = 'B0FPMDS99K';

-- klarus-e5: B0CNBL41QG -> B0D9JRCYB6
UPDATE affiliate_links al
SET asin = 'B0D9JRCYB6',
    affiliate_url = 'https://www.amazon.com/dp/B0D9JRCYB6?tag=flashlightrat-20',
    updated_at = NOW()
FROM flashlights f
WHERE f.id = al.flashlight_id
  AND f.slug = 'klarus-e5'
  AND al.provider = 'amazon'
  AND al.region_code = 'US'
  AND al.asin = 'B0CNBL41QG';

-- klarus-hm1: B0DMN1S83X -> B0DMN1S83X (same ASIN, was mis-flagged)
-- No change needed - just documenting

-- klarus-xt21x-pro: B09PTYKPKQ -> B0HQ6GWLWY
UPDATE affiliate_links al
SET asin = 'B0HQ6GWLWY',
    affiliate_url = 'https://www.amazon.com/dp/B0HQ6GWLWY?tag=flashlightrat-20',
    updated_at = NOW()
FROM flashlights f
WHERE f.id = al.flashlight_id
  AND f.slug = 'klarus-xt21x-pro'
  AND al.provider = 'amazon'
  AND al.region_code = 'US'
  AND al.asin = 'B09PTYKPKQ';

-- lumintop-gt-nano: B0F5B3WZ59 -> B0F5B3WZ59 (same ASIN, was mis-flagged)
-- No change needed - just documenting

-- lumintop-thor-mini: B0D7Q6G4WN -> B0D7Q6G4WN (same ASIN, was mis-flagged)
-- No change needed - just documenting

-- maglite-mini-led-2aa: B00938T182 -> B000F5CRL0
UPDATE affiliate_links al
SET asin = 'B000F5CRL0',
    affiliate_url = 'https://www.amazon.com/dp/B000F5CRL0?tag=flashlightrat-20',
    updated_at = NOW()
FROM flashlights f
WHERE f.id = al.flashlight_id
  AND f.slug = 'maglite-mini-led-2aa'
  AND al.provider = 'amazon'
  AND al.region_code = 'US'
  AND al.asin = 'B00938T182';

-- maglite-ml300l-led: B07KLW5G4N -> B07KLW5G4N (same ASIN, was mis-flagged)
-- No change needed - just documenting

-- nitecore-p20ix: B094YQQ9VM -> B0H7FRH1KZ
UPDATE affiliate_links al
SET asin = 'B0H7FRH1KZ',
    affiliate_url = 'https://www.amazon.com/dp/B0H7FRH1KZ?tag=flashlightrat-20',
    updated_at = NOW()
FROM flashlights f
WHERE f.id = al.flashlight_id
  AND f.slug = 'nitecore-p20ix'
  AND al.provider = 'amazon'
  AND al.region_code = 'US'
  AND al.asin = 'B094YQQ9VM';

-- olight-baton-4: B0CHFM3GXB -> B0CHFM3GXB (same ASIN, was mis-flagged)
-- No change needed - just documenting

-- orcatorch-d710: B091TVY7YR -> B0HCY7Y18B
UPDATE affiliate_links al
SET asin = 'B0HCY7Y18B',
    affiliate_url = 'https://www.amazon.com/dp/B0HCY7Y18B?tag=flashlightrat-20',
    updated_at = NOW()
FROM flashlights f
WHERE f.id = al.flashlight_id
  AND f.slug = 'orcatorch-d710'
  AND al.provider = 'amazon'
  AND al.region_code = 'US'
  AND al.asin = 'B091TVY7YR';

-- orcatorch-dc710: B0D2RML9CX -> B0HD7DZH6R
UPDATE affiliate_links al
SET asin = 'B0HD7DZH6R',
    affiliate_url = 'https://www.amazon.com/dp/B0HD7DZH6R?tag=flashlightrat-20',
    updated_at = NOW()
FROM flashlights f
WHERE f.id = al.flashlight_id
  AND f.slug = 'orcatorch-dc710'
  AND al.provider = 'amazon'
  AND al.region_code = 'US'
  AND al.asin = 'B0D2RML9CX';

-- princeton-tec-sector-5: B07BLMVXHW -> B09T8VS37Y
UPDATE affiliate_links al
SET asin = 'B09T8VS37Y',
    affiliate_url = 'https://www.amazon.com/dp/B09T8VS37Y?tag=flashlightrat-20',
    updated_at = NOW()
FROM flashlights f
WHERE f.id = al.flashlight_id
  AND f.slug = 'princeton-tec-sector-5'
  AND al.provider = 'amazon'
  AND al.region_code = 'US'
  AND al.asin = 'B07BLMVXHW';

-- sofirn-lt1: B097MN6P1B -> B0H6J68BTC
UPDATE affiliate_links al
SET asin = 'B0H6J68BTC',
    affiliate_url = 'https://www.amazon.com/dp/B0H6J68BTC?tag=flashlightrat-20',
    updated_at = NOW()
FROM flashlights f
WHERE f.id = al.flashlight_id
  AND f.slug = 'sofirn-lt1'
  AND al.provider = 'amazon'
  AND al.region_code = 'US'
  AND al.asin = 'B097MN6P1B';

-- sofirn-sc31-pro: B09L1634X6 -> B0HCB9ZNB1
UPDATE affiliate_links al
SET asin = 'B0HCB9ZNB1',
    affiliate_url = 'https://www.amazon.com/dp/B0HCB9ZNB1?tag=flashlightrat-20',
    updated_at = NOW()
FROM flashlights f
WHERE f.id = al.flashlight_id
  AND f.slug = 'sofirn-sc31-pro'
  AND al.provider = 'amazon'
  AND al.region_code = 'US'
  AND al.asin = 'B09L1634X6';

-- sofirn-sd05: B088WDMDPT -> B0GQGF9RBL
UPDATE affiliate_links al
SET asin = 'B0GQGF9RBL',
    affiliate_url = 'https://www.amazon.com/dp/B0GQGF9RBL?tag=flashlightrat-20',
    updated_at = NOW()
FROM flashlights f
WHERE f.id = al.flashlight_id
  AND f.slug = 'sofirn-sd05'
  AND al.provider = 'amazon'
  AND al.region_code = 'US'
  AND al.asin = 'B088WDMDPT';

-- sofirn-sp31-v3: B0CYLQ35C7 -> B0H6JL6TRR
UPDATE affiliate_links al
SET asin = 'B0H6JL6TRR',
    affiliate_url = 'https://www.amazon.com/dp/B0H6JL6TRR?tag=flashlightrat-20',
    updated_at = NOW()
FROM flashlights f
WHERE f.id = al.flashlight_id
  AND f.slug = 'sofirn-sp31-v3'
  AND al.provider = 'amazon'
  AND al.region_code = 'US'
  AND al.asin = 'B0CYLQ35C7';

-- sofirn-sp35t: B0BJ27NMJD -> B0BJ27NMJD (same ASIN, was mis-flagged)
-- No change needed - just documenting

-- surefire-g2x-pro: B009F7J960 -> B00H1P28NO
UPDATE affiliate_links al
SET asin = 'B00H1P28NO',
    affiliate_url = 'https://www.amazon.com/dp/B00H1P28NO?tag=flashlightrat-20',
    updated_at = NOW()
FROM flashlights f
WHERE f.id = al.flashlight_id
  AND f.slug = 'surefire-g2x-pro'
  AND al.provider = 'amazon'
  AND al.region_code = 'US'
  AND al.asin = 'B009F7J960';

-- surefire-g2x-tactical: B009F7J8RA -> B009F7J8RA (same ASIN, was mis-flagged)
-- No change needed - just documenting

-- surefire-x300-ultra: B07KH2VJT9 -> B07KGVVJT2
UPDATE affiliate_links al
SET asin = 'B07KGVVJT2',
    affiliate_url = 'https://www.amazon.com/dp/B07KGVVJT2?tag=flashlightrat-20',
    updated_at = NOW()
FROM flashlights f
WHERE f.id = al.flashlight_id
  AND f.slug = 'surefire-x300-ultra'
  AND al.provider = 'amazon'
  AND al.region_code = 'US'
  AND al.asin = 'B07KH2VJT9';

-- underwater-kinetics-light-cannon: B07F6VZ3LS -> B00C5OUNAQ
UPDATE affiliate_links al
SET asin = 'B00C5OUNAQ',
    affiliate_url = 'https://www.amazon.com/dp/B00C5OUNAQ?tag=flashlightrat-20',
    updated_at = NOW()
FROM flashlights f
WHERE f.id = al.flashlight_id
  AND f.slug = 'underwater-kinetics-light-cannon'
  AND al.provider = 'amazon'
  AND al.region_code = 'US'
  AND al.asin = 'B07F6VZ3LS';

-- wurkkos-dl06: B0FT7G4DQF -> B0BGP3G47V
UPDATE affiliate_links al
SET asin = 'B0BGP3G47V',
    affiliate_url = 'https://www.amazon.com/dp/B0BGP3G47V?tag=flashlightrat-20',
    updated_at = NOW()
FROM flashlights f
WHERE f.id = al.flashlight_id
  AND f.slug = 'wurkkos-dl06'
  AND al.provider = 'amazon'
  AND al.region_code = 'US'
  AND al.asin = 'B0FT7G4DQF';

-- wurkkos-dl30: B0D4DSK2GC -> B0GV2MGM3G
UPDATE affiliate_links al
SET asin = 'B0GV2MGM3G',
    affiliate_url = 'https://www.amazon.com/dp/B0GV2MGM3G?tag=flashlightrat-20',
    updated_at = NOW()
FROM flashlights f
WHERE f.id = al.flashlight_id
  AND f.slug = 'wurkkos-dl30'
  AND al.provider = 'amazon'
  AND al.region_code = 'US'
  AND al.asin = 'B0D4DSK2GC';

-- wurkkos-fc12: B0DY7RVP5W -> B0H9WSHP8M
UPDATE affiliate_links al
SET asin = 'B0H9WSHP8M',
    affiliate_url = 'https://www.amazon.com/dp/B0H9WSHP8M?tag=flashlightrat-20',
    updated_at = NOW()
FROM flashlights f
WHERE f.id = al.flashlight_id
  AND f.slug = 'wurkkos-fc12'
  AND al.provider = 'amazon'
  AND al.region_code = 'US'
  AND al.asin = 'B0DY7RVP5W';

-- wurkkos-ts23: B0DLWHLXLR -> B0HFZY3XWX
UPDATE affiliate_links al
SET asin = 'B0HFZY3XWX',
    affiliate_url = 'https://www.amazon.com/dp/B0HFZY3XWX?tag=flashlightrat-20',
    updated_at = NOW()
FROM flashlights f
WHERE f.id = al.flashlight_id
  AND f.slug = 'wurkkos-ts23'
  AND al.provider = 'amazon'
  AND al.region_code = 'US'
  AND al.asin = 'B0DLWHLXLR';

-- wurkkos-ts28: B0FNWFDJT9 -> B0GWKPTGKR
UPDATE affiliate_links al
SET asin = 'B0GWKPTGKR',
    affiliate_url = 'https://www.amazon.com/dp/B0GWKPTGKR?tag=flashlightrat-20',
    updated_at = NOW()
FROM flashlights f
WHERE f.id = al.flashlight_id
  AND f.slug = 'wurkkos-ts28'
  AND al.provider = 'amazon'
  AND al.region_code = 'US'
  AND al.asin = 'B0FNWFDJT9';

-- SUCCESSOR SWAPS: Update ASIN and add note to description

-- thrunite-tc20-v2: B0BLSDL8QH -> B0G46QJ7T4 (now TC20 V3)
UPDATE affiliate_links al
SET asin = 'B0G46QJ7T4',
    affiliate_url = 'https://www.amazon.com/dp/B0G46QJ7T4?tag=flashlightrat-20',
    updated_at = NOW()
FROM flashlights f
WHERE f.id = al.flashlight_id
  AND f.slug = 'thrunite-tc20-v2'
  AND al.provider = 'amazon'
  AND al.region_code = 'US'
  AND al.asin = 'B0BLSDL8QH';

UPDATE flashlights
SET description = CASE
    WHEN description NOT LIKE '%Now sold as the TC20 V3%'
    THEN description || ' Now sold as the TC20 V3.'
    ELSE description
  END,
  updated_at = NOW()
WHERE slug = 'thrunite-tc20-v2';

-- sofirn-if22a: B09SV4Q4PF -> B0HD6DQLZH (now IF22A V2)
UPDATE affiliate_links al
SET asin = 'B0HD6DQLZH',
    affiliate_url = 'https://www.amazon.com/dp/B0HD6DQLZH?tag=flashlightrat-20',
    updated_at = NOW()
FROM flashlights f
WHERE f.id = al.flashlight_id
  AND f.slug = 'sofirn-if22a'
  AND al.provider = 'amazon'
  AND al.region_code = 'US'
  AND al.asin = 'B09SV4Q4PF';

UPDATE flashlights
SET description = CASE
    WHEN description NOT LIKE '%Now sold as the IF22A V2%'
    THEN description || ' Now sold as the IF22A V2.'
    ELSE description
  END,
  updated_at = NOW()
WHERE slug = 'sofirn-if22a';

-- lumintop-tool-aa-2: B07BLTP9ZD -> B07BLTP9ZD (same ASIN, now sold as Tool AA 3.0)
UPDATE flashlights
SET description = CASE
    WHEN description NOT LIKE '%Now sold as the Tool AA 3.0%'
    THEN description || ' Now sold as the Tool AA 3.0.'
    ELSE description
  END,
  updated_at = NOW()
WHERE slug = 'lumintop-tool-aa-2';

-- rovyvon-aurora-a3: B08RZ9Y7QT -> B0BP2GFL31 (now Aurora A3 4th gen)
UPDATE affiliate_links al
SET asin = 'B0BP2GFL31',
    affiliate_url = 'https://www.amazon.com/dp/B0BP2GFL31?tag=flashlightrat-20',
    updated_at = NOW()
FROM flashlights f
WHERE f.id = al.flashlight_id
  AND f.slug = 'rovyvon-aurora-a3'
  AND al.provider = 'amazon'
  AND al.region_code = 'US'
  AND al.asin = 'B08RZ9Y7QT';

UPDATE flashlights
SET description = CASE
    WHEN description NOT LIKE '%Now sold as the Aurora A3 4th gen%'
    THEN description || ' Now sold as the Aurora A3 4th gen.'
    ELSE description
  END,
  updated_at = NOW()
WHERE slug = 'rovyvon-aurora-a3';

-- REMOVE INVALID LINK: fenix-tk22-v2 (B09WT6DQSL is actually TK20R V2)
UPDATE affiliate_links al
SET is_active = FALSE,
    updated_at = NOW()
FROM flashlights f
WHERE f.id = al.flashlight_id
  AND f.slug = 'fenix-tk22-v2'
  AND al.provider = 'amazon'
  AND al.region_code = 'US'
  AND al.asin = 'B09WT6DQSL';

COMMIT;
