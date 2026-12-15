---
title: "Housing Affordability"
description: "Australian house prices in years of income and years of net rent, measured against a local threshold, from 1870 to the present."
layout: "housing-affordability"
tool_type: "chart"
math: true
---

The chart shows the mean Australian dwelling price in years of income and in years of net rent, from 1870 to the present.

### Years of income

$$
\text{Price to income}_t = \frac{P_t}{Y_t / A_t}
$$

\(P_t\) is the mean dwelling price, \(Y_t\) is nominal gross domestic product, and \(A_t\) is the adult population. GDP per adult is a broad proxy for income: it includes wages, profits, rents and government output. The reading is the number of years of income generated per adult the dwelling is worth.

### Years of net rent

$$
\text{Price to rent}_t = \frac{100}{y_t}
$$

\(y_t\) is the net rental yield in per cent. The reading is the number of years of rent the dwelling is worth.

Both measures are ratios in years. There is no index and no base year.

### The local threshold

$$
\begin{gathered}
T_t = \operatorname{Huber}\left(X_{t-15},\ldots,X_{t+14}\right) + \\
\quad \operatorname{SD}\left(X_{t-15},\ldots,X_{t+14}\right)
\end{gathered}
$$

\(X_t\) is the ratio and \(T_t\) is its threshold over a centred thirty-year window. Huber is a robust average: it behaves like a mean for ordinary observations and like a median when one is extreme. A year above the threshold is marked amber. A year that clears the threshold once, with no breach within two years either side, is not marked; the clean-up rule drops these isolated signals. Because the threshold moves with the ratio, it measures how far the ratio has moved above its own recent range, not whether housing is expensive in absolute terms.

The rent measure uses a net yield, benchmarked to observed net yields and extended with rent and price indices. It sits below the gross yields quoted in listings. The net rent series starts in 1901. Rent is flagged across 1959 to 1962, where the consumer price index rent series changed basis and the net yield jumps. Stress is not assessed in that window.

**Data Sources**

- JST Macrohistory Database, Australia, 1870 to 2020
- Australian Bureau of Statistics, national accounts, population and dwelling prices, 2021 onward
- Organisation for Economic Co-operation and Development, house price and rent indices
- Reserve Bank of Australia, consumer price index

Sources, construction and limitations are in the [method notes](/blog/data/housing-cycles/readme/) for the [housing cycles study](/blog/australian-housing-cycles/).

