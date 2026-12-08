# Successor Note Regex Tests

The successor note extraction regex in `page.tsx` extracts "Now sold as the X." from product descriptions, where X can contain internal periods (e.g. version numbers like "3.0" or "v2.1").

## Regex

```typescript
const successorNote = data.description?.match(/Now sold as the (?:(?!\.\s|\.$).)+\./)?.[0] || null;
```

The regex stops at a period followed by space or end-of-string (sentence-ending period), not at internal periods in version numbers.

## Test Cases

### ✓ Basic successor note
```
Input: "A great flashlight. Now sold as the TC20 V3."
Expected: "Now sold as the TC20 V3."
```

### ✓ Version number with decimal point (3.0)
```
Input: "Pocket-sized flashlight. Now sold as the Tool AA 3.0."
Expected: "Now sold as the Tool AA 3.0."
```

### ✓ Version with decimal at end (v2.1)
```
Input: "Compact EDC light. Now sold as the IF22A V2.1."
Expected: "Now sold as the IF22A V2.1."
```

### ✓ "gen" suffix (4th gen)
```
Input: "Ultra-portable carry. Now sold as the Aurora A3 4th gen."
Expected: "Now sold as the Aurora A3 4th gen."
```

### ✓ Multiple periods in version (v1.2.3)
```
Input: "High-output flashlight. Now sold as the Model X v1.2.3."
Expected: "Now sold as the Model X v1.2.3."
```

### ✓ Note at end of description
```
Input: "A tactical flashlight with 1000 lumens. Now sold as the V2."
Expected: "Now sold as the V2."
```

### ✓ Note with following sentence
```
Input: "Great light. Now sold as the V3. IPX8 rated."
Expected: "Now sold as the V3." (stops at first sentence-ending period)
```

### ✓ No successor note
```
Input: "A great flashlight with 1000 lumens."
Expected: null
```

## Real-World Examples (from data/manual_catalog.csv)

### thrunite-tc20-v2
```
Input: "...The solid build quality with aggressive knurling and IPX8 waterproofing makes it suitable for harsh conditions while remaining comfortable to carry daily. Now sold as the TC20 V3."
Expected: "Now sold as the TC20 V3."
```

### lumintop-tool-aa-2
```
Input: "...One of the most-recommended budget enthusiast lights with IPX8 waterproofing — a perennial top pick for value-focused everyday carry. Now sold as the Tool AA 3.0."
Expected: "Now sold as the Tool AA 3.0."
```

### sofirn-if22a
```
Input: "...Outstanding throw-per-dollar value — one of the best budget thrower flashlights for hunting, search, and outdoor use. Now sold as the IF22A V2."
Expected: "Now sold as the IF22A V2."
```

### rovyvon-aurora-a3
```
Input: "...A top-rated keychain flashlight under $30 for every-day-pocket performance. Now sold as the Aurora A3 4th gen."
Expected: "Now sold as the Aurora A3 4th gen."
```

## Manual Testing

To verify the regex works correctly, run these commands in browser console on a review page:

```javascript
// Test the regex
const regex = /Now sold as the (?:(?!\.\s|\.$).)+\./;

console.log("Tool AA 3.0:", "Now sold as the Tool AA 3.0.".match(regex)?.[0]);
// Expected: "Now sold as the Tool AA 3.0."

console.log("IF22A V2.1:", "Now sold as the IF22A V2.1.".match(regex)?.[0]);
// Expected: "Now sold as the IF22A V2.1."

console.log("With sentence:", "Great light. Now sold as the V3. IPX8 rated.".match(regex)?.[0]);
// Expected: "Now sold as the V3."
```
