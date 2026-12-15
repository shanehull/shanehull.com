---
title: "Housing cycles dataset: method notes"
description: "Sources, construction and limitations for the long-run Australian housing affordability dataset."
layout: "plain"
math: true
back: "/blog/australian-housing-cycles/"
backLabel: "Housing Cycles"
build:
  list: never
---

# Long-run Australian housing affordability, 1870 to 2026

Annual dataset behind the long-run affordability study. The series is assembled from the sources below, with the historical spine from the JST database and recent years extended from ABS, OECD and RBA data.

## What the series measures

| Column              | Unit         | Definition                                                        |
| ------------------- | ------------ | ----------------------------------------------------------------- |
| `date`              | ISO date     | Year marker, always January 1                                     |
| `price_nominal`     | dollars      | Mean residential dwelling price, dollars of the day               |
| `price_real`        | 2025 dollars | `price_nominal` deflated by the consumer price index              |
| `price_real_peak`   | 2025 dollars | Real price at each cycle peak, blank elsewhere                    |
| `price_real_trough` | 2025 dollars | Real price at each cycle trough, blank elsewhere                  |
| `income_per_adult`  | dollars      | Nominal gross domestic product divided by adults aged 20 and over |
| `pti_years`         | years        | `price_nominal / income_per_adult`                                |
| `pti_threshold`     | years        | Affordability threshold for `pti_years`, defined below            |
| `pti_stress`        | 0 or 1       | `pti_years` above `pti_threshold`, after clean-up                 |
| `yield_net`         | per cent     | Net rental yield on the dwelling stock                            |
| `ptr_years`         | years        | `100 / yield_net`, the price in years of net rent                 |
| `ptr_threshold`     | years        | Affordability threshold for `ptr_years`                           |
| `ptr_stress`        | 0 or 1       | `ptr_years` above `ptr_threshold`, after clean-up                 |
| `cpi`               | index        | Consumer price index, 1990 = 100                                  |
| `gdp_nominal`       | $ million    | Nominal gross domestic product, calendar year                     |
| `population`        | thousands    | Estimated resident population                                     |
| `adults`            | thousands    | Population aged 20 and over                                       |
| `adult_share`       | ratio        | `adults / population`                                             |
| `house_price_index` | index        | Nominal house price index, 1990 = 100                             |
| `splice`            | 0 or 1       | Year inside the wartime price control window                      |
| `rent_break`        | 0 or 1       | Year inside the rent data break                                   |

## The stress detector

The detector follows Shmygel and Hoesli (2025), _Housing Prices, Wars, and Epidemics over Six Centuries_. A year is an affordability stress year when the ratio exceeds a local threshold:

$$
T_t = \operatorname{Huber}\left(x_{t-15},\ldots,x_{t+14}\right) + \operatorname{SD}\left(x_{t-15},\ldots,x_{t+14}\right)
$$

The Huber moving average is the M-estimator of location, solved by iteratively reweighted least squares, with the tuning constant set to 1.5 times the median absolute deviation of the window. The standard deviation uses the same window. The window is 30 years, clipped at the ends of the sample, matching the paper's Appendix E.

A single stressed year is dropped when no stress was detected in the two preceding and two following years, which is the paper's clean-up rule. Signals inside the flagged data-quality windows are reported as missing rather than zero.

The paper reports robustness across 20, 30, 40 and 50-year windows. Shorter windows keep more high-frequency variation and flag more episodes; longer windows combine adjacent peaks and flag fewer.

## Cycle dating

Turning points are dated on the real price series (`price_real`) using the Harding and Pagan rule as applied by Bracke (2013) and Shmygel and Hoesli (2025). A year is a local peak when the two years on each side are lower, and a local trough when they are higher. Peaks and troughs must alternate. When two points of the same kind appear in sequence, the one with the larger absolute change from the preceding opposite point is kept.

A phase runs from one turning point to the next. Phases are written to `phases.csv`:

| Column            | Meaning                                                                       |
| ----------------- | ----------------------------------------------------------------------------- |
| `phase`           | `expansion` from a trough to a peak, or `contraction` from a peak to a trough |
| `start_year`      | First year of the phase                                                       |
| `end_year`        | Last year of the phase                                                        |
| `years`           | Duration in years                                                             |
| `change_pct`      | Change in the real price over the phase, negative for contractions            |
| `contains_stress` | 1 when any year in the phase is an affordability stress year                  |
| `spans_splice`    | 1 when the phase crosses the 1942 to 1952 price control window                |

Complete cycles are formed peak to peak and written to `cycles.csv`:

| Column              | Meaning                                                      |
| ------------------- | ------------------------------------------------------------ |
| `peak`, `trough`    | Turning points that open the cycle                           |
| `next_peak`         | Peak that closes the cycle                                   |
| `years`             | Peak-to-peak duration                                        |
| `contraction_years` | Peak to trough                                               |
| `expansion_years`   | Trough to next peak                                          |
| `fall_pct`          | Real price change, peak to trough                            |
| `rise_pct`          | Real price change, trough to next peak                       |
| `initial_fall_pct`  | Real price change in the first year after the peak           |
| `contains_stress`   | 1 when any year in the cycle is an affordability stress year |
| `spans_splice`      | 1 when the cycle crosses the price control window            |
| `reliable`          | 0 when the cycle should not be used                          |

Phases and cycles marked `spans_splice` are not usable: the 1949 to 1950 phase reports a 112.9 per cent rise in one year, which is the release of the price control, not a market move.

`robustness.csv` re-runs the detector at window lengths of 20, 30, 40 and 50 years and reports stress years, episodes, mean episode length and the number of stress cycles.

## Sources

**House prices, 1870 to 2020.** Jordà-Schularick-Taylor Macrohistory Database, release R6, country series for Australia, variable `hpnom`. The database documents this series as Stapledon (2012), which is ABS Cat. 6416.0 from 1986 and Stapledon's own collection before that. The trimmed extract is committed as `internal/data/jst_australia.csv` and is licensed CC BY-NC-SA 4.0.

Cite as: Jordà, Ò., Schularick, M., and Taylor, A. M. (2017). Macrofinancial History and the New Business Cycle Facts. In _NBER Macroeconomics Annual 2016_, volume 31. University of Chicago Press.

**House prices, 2021 to 2026.** OECD house price index, `AUS`, `HPI`, quarterly, from `OECD.ECO.MPD:DSD_AN_HOUSE_PRICES@DF_HOUSE_PRICES`. Annual values are the mean of the quarters. Growth is applied to the 2020 level of the JST series.

**Nominal GDP, 1870 to 2020.** JST `gdp`, local currency millions. **2021 to 2026.** ABS Australian National Accounts: Key Aggregates (`ANA_AGG`), series `M3.GPM.20.AUS.Q`, current prices, seasonally adjusted, quarterly.

**Population, 1870 to 2020.** JST `pop`, thousands. **2021 to 2026.** ABS Estimated Resident Population (`ERP_Q`), June quarter, growth applied to the 2020 level.

**Adult share, 1901 to 2021.** ABS Historical Population, 2021 release, data cube `HPDC2`, Table 1, persons aged 20 and over as a share of total population. Census counts for 1901 and 1911, annual from 1921, with linear interpolation between the census years. **1870 to 1900** holds the 1901 share. **2022 to 2026** uses `ERP_Q` age bands.

**Consumer prices, 1870 to 2020.** JST `cpi`. **2021 to 2026.** Reserve Bank of Australia Table G1, consumer price index, all groups, quarterly.

**Rent, 1901 to 2020.** JST `housing_rent_yd`, from the Rates of Return on Everything dataset. It is a **net** yield: rental income net of maintenance, ground rent and other irrecoverable expenditure, benchmarked to Investment Property Database net yields and extrapolated with a rent price index and the house price index (Knoll, Schularick and Steger, 2017; Knoll, 2017). It is not an observed yield and not the gross yield used by the short-run tools. **2021 to 2025.** The OECD rent price index divided by the OECD house price index, calibrated to the 2020 JST yield. 2026 is not published.

**Price level anchor.** ABS Residential Dwellings: Values, Mean Price and Number by State and Territories (`RES_DWELL_ST`), measure 5, region `AUS`, mean of the four quarters of 2025, $1,045,450. The anchor sets the level of the price series and does not affect the ratio's shape.

## Construction

All growth rates after 2020 are spliced onto the 2020 level of the JST series. Ratios are computed from nominal quantities, so they are unaffected by the deflator.

The ratio uses nominal GDP per adult rather than per capita. Household size fell from about 4.5 persons in 1880 to about 2.5 today, so a per-capita ratio rises mechanically as each dwelling serves fewer people. Shmygel and Hoesli use per capita because no household series exists for Stockholm over six centuries. Stapledon used per adult for Australia and argued for it. Per capita is recoverable from the published columns.

GDP per adult is a broad proxy for income: it includes wages, profits, rents and government output. Household income and wage series are narrower and are not available on a consistent basis across the period.

Price to rent is the reciprocal of the net yield. A rise in `ptr_years` means a dwelling costs more years of rent than before.

## Data quality windows

Two windows are flagged rather than repaired. Both are changes in how the statistics were constructed, not market events.

**Price control, 1942 to 1952.** Stapledon estimated a pegged price for 1943 to 1949 and the 1950 observation is the first from the post-control sales series. The published price is flat for seven years and then rises 132 per cent in one year. `pti_stress` is missing across the window. Flagged in `splice`.

**Rent data break, 1959 to 1962.** The CPI rent series was not published separately between 1959/60 and 1967/68 and survives only inside the housing index. The JST net yield moves from 3.45 per cent in 1960 to 5.23 per cent in 1961 and back to 4.03 per cent in 1962. `ptr_stress` is missing across the break. Flagged in `rent_break`.

Rent controls also distorted measured rents for roughly two decades after the war. Stapledon puts the understatement of rent growth by the ABS rent index at about 2.4 per cent a year between 1947 and 1966, or 55 per cent cumulatively. That bias does not produce a spike, so it is not flagged, but the level of price to rent in the 1950s and 1960s is less reliable than at the endpoints.

## Known limitations

The house price series to 1943 is the median asking price for residential buildings in Sydney and Melbourne, not a transaction price for the national dwelling stock. From 1943 to 1970 it is a Sydney and Melbourne sales series.

The ratio measures price against income per adult. It is not a household affordability measure, and it says nothing about interest rates, credit availability or the distribution of income.

The threshold is local, so it rises with a sustained shift in the ratio. A permanent change in the level of the ratio will eventually stop registering as stress. That is a property of the method, not a statement that affordability has improved.

The window is clipped at both ends of the sample, so threshold values in the first and last 15 years are computed from fewer observations than the interior.

2026 is a partial year. Prices, GDP and the consumer price index cover the quarters published at the time of the build.

## Licence

The JST extract is redistributed under CC BY-NC-SA 4.0 and carries the attribution above. ABS, OECD and RBA material is used under its respective open licence.
