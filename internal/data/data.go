// Package data embeds source-controlled data assets used by chart tools.
package data

import _ "embed"

// GoldPriceCSV is the monthly gold price in USD per troy ounce, one row per
// month as `month,price`. Source: World Bank Pink Sheet (London fix), 1960
// through 2024. Months after the last embedded row are appended at runtime by
// callers from a live source scaled to this series.
//
//go:embed gold_price.csv
var GoldPriceCSV []byte

// HousingCyclesCSV is the annual Australian housing series built by
// cmd/house-cycles and published under content/blog/data/housing-cycles. The
// affordability tool embeds the same rows the download serves.
//
//go:embed housing_cycles.csv
var HousingCyclesCSV []byte
