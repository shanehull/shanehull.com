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
// cmd/house-cycles and published under content/blog/data/housing-cycles. It is
// the affordability tool's fallback when the live sources cannot be fetched.
//
//go:embed housing_cycles.csv
var HousingCyclesCSV []byte

// JSTAustraliaCSV is the Jordà-Schularick-Taylor Australian history that the
// live housing series is spliced onto after 2020.
//
//go:embed jst_australia.csv
var JSTAustraliaCSV []byte
