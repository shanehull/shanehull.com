---
title: Australian Housing Cycles and Affordability, 1870 to 2026
date: 2026-12-14
description: Every year of Australian house prices from 1870 to 2026, dated into cycles and measured against a local affordability threshold.
tags:
  - housing
  - housing-affordability
  - australian-property
  - capital-cycle
  - economic-history
---

Housing is the largest asset most households own and the largest single store of household wealth in the country. The ratio of house prices to income is a common measure of affordability, and it has roughly doubled since the mid-1990s.

Australia has an unusually long record of house prices. The series used here begins in 1870, which gives 157 annual observations. That is long enough to contain several complete cycles, two world wars, the Depression, financial deregulation and the pandemic.

This study asks two questions of that record. The first is descriptive: when did Australian house prices rise and fall, and how large were those swings? The second is about affordability: when did prices become stretched relative to the income available to buy them, and how did the cycles in which that happened differ from the rest?

The method follows Shmygel and Hoesli (2025), who apply it to Stockholm from 1420 to 2021. Housing cycles are dated from turning points in real prices, meaning prices adjusted for inflation. Affordability is measured as the ratio of the price of a dwelling to the income generated per adult, and a year counts as affordability stress when that ratio rises above a threshold built from the surrounding thirty years.

Two results stand out. Australian housing has completed twenty cycles since 1874, averaging 7.4 years. Three of them cross the wartime price control of 1942 to 1952, when the published price was fixed by regulation rather than set by buyers and sellers, so their turning points are not market events. That leaves seventeen usable cycles. Seven of them contain at least one year of affordability stress, meaning a year in which the price-to-income ratio is unusually high relative to the surrounding thirty years.

## Prices, income and rent

The analysis uses three series: the price of a dwelling, the income available to buy it, and rent.

### Prices

The price series is a continuous annual estimate of the mean Australian dwelling price, expressed in dollars of the day. Three sources are chained. From 1870 to 2020 the series comes from the Jordà-Schularick-Taylor Macrohistory Database (JST). That database attributes the Australian series to Stapledon (2012), which combines his own collection from 1880 with the Australian Bureau of Statistics (ABS) price index from 1986. The 1870s are extrapolated by the database and are indicative only. From 2021 onward the Organisation for Economic Co-operation and Development (OECD) house price index supplies the annual growth. Each source overlaps the next, so the change of source does not create a step in the series.

Prices are converted to real terms with the consumer price index, which comes from the Reserve Bank of Australia (RBA) and the same database.

A price index records changes relative to a base year, so an index reading of 760 means prices are 7.6 times their level in that year. To become a series of prices, one year has to be anchored to a published value. The anchor is the ABS mean residential dwelling price of $1,045,450 in 2025, an average across all dwellings rather than a median across the ones that sold. Every other year is scaled from it, which puts the average dwelling at roughly $76,000 in 1880 in 2025 dollars and at $1,049,255 in 2026. A different anchor would scale every price by the same proportion and leave every percentage change and every ratio unchanged.

### Income

Income is nominal gross domestic product, meaning output not adjusted for inflation, divided by the number of adults aged 20 and over. Gross domestic product is a broad measure: it includes wages, profits, rents and the output of government. Per adult it is a crude proxy for the income an economy generates per potential earner. Household income and wages are narrower measures, and neither is available on a consistent basis across 157 years.

The denominator is adults rather than persons for a specific reason. The average Australian household fell from about 4.5 people in 1880 to about 2.5 in 2026. A ratio of price to income per person therefore rises mechanically over time, because each dwelling serves fewer people than it used to. Dividing by adults removes most of that drift, though not all of it, since adults per dwelling also fell.

Dividing the price by income per adult gives a number in years. It answers a concrete question: how many years of the income generated per adult would be needed to buy the average dwelling outright, before tax, interest and living costs. In 1880 the answer is 2.9 years. In 2026 it is 7.6 years.

<img src="/blog/images/housing-data.svg?v=2026-12-15a" alt="Real Australian house prices in 2025 dollars on a logarithmic scale, and the price-to-income ratio in years of income per adult, 1870 to 2026" width="900" />

<p><em>Upper panel: mean dwelling price in 2025 dollars, logarithmic scale. Lower panel: price in years of income per adult. The shaded band is the price control of 1942 to 1952, when the published price was set by regulation rather than by the market. Source: JST, ABS, OECD, RBA.</em></p>

### Rents

Rent enters as the net rental yield, which is rental income after maintenance, ground rent and other costs, divided by the value of the dwelling stock. Dividing one by the yield gives the price in years of rent. This series starts in 1901, because that is where the Australian rental data start. It is a modelled series rather than an observed one, and it is net rather than gross, so it is not comparable with the gross yields quoted in property listings.

### The main limitation

One limitation applies to the whole price series. Before 1943 the price is the median asking price for residential buildings in Sydney and Melbourne, collected from newspaper property reports. From 1943 it tracks those two cities, and the national index begins in 1986. The early levels describe two cities rather than a continent.

## Measuring affordability

The price-to-income ratio tells you how expensive housing is. Affordability, in the sense used here, is about how quickly that ratio is moving away from where it has recently been.

### Why the threshold is local in time

A single average across the whole record would not work. Over 156 years the ratio has shifted level several times, most obviously after the financial deregulation of the 1990s. A threshold set against a century-wide average would call the 1950s cheap and the 2010s expensive on the strength of a structural change, and would say little about either.

The threshold is therefore local in time: each year is judged against the thirty years around it. For each year it is a Huber moving average of the ratio over a thirty-year window centred on that year, plus one standard deviation of the ratio over the same window. The Huber average is less sensitive to a single extreme observation than a simple mean. The standard deviation widens the threshold when the ratio is volatile and narrows it when the ratio is stable. The thirty-year window and the one-standard-deviation band are the paper's choices. The section on robustness re-runs the affordability test with 20, 40 and 50-year windows.

### When affordability is stressed

A year counts as affordability stress when the ratio sits above that sum. Two examples. In 1974 the ratio was 4.03 years of income and the threshold was 3.81, so 1974 counts as stressed. In 2003 the ratio was 5.96 years and the threshold was 6.28, so 2003 does not, even though the ratio was far higher. The threshold moves with the era. A signal that appears in a single year, with no signal in the two years before or after, is discarded. That is the paper's clean-up rule.

Of the 146 years that can be assessed, which is the record minus the flagged windows, fifteen sit above the threshold. The clean-up rule drops 1870, at the truncated start of the sample, and 2017, an isolated breach, leaving thirteen. That is nine per cent of the sample. They cluster into four episodes. Following the paper, signals within two years of each other count as one episode, so 1920 and 1922 are one, and 1929, 1931 and 1932 are one.

| Episode      | Stressed years |
| ------------ | -------------- |
| 1887 to 1891 | 5              |
| 1920 to 1922 | 2              |
| 1929 to 1932 | 3              |
| 1973 to 1975 | 3              |

The episodes contain between two and five stressed years, because the threshold rises with the ratio. The ratio rises for longer before a breach than the breach itself: it rose across the fourteen years of the 1960 to 1974 cycle and cleared the threshold only in the last three. It has risen for three decades since the mid-1990s without a sustained breach.

The figure below shows the ratio with its threshold. The solid line is the price in years of income per adult. The dashed line is the threshold, and amber marks the stress years after the clean-up rule.

<img src="/blog/images/housing-income.svg?v=2026-12-15a" alt="Price to income in years of income per adult, with a rolling affordability threshold and years of affordability stress highlighted" width="900" />

<p><em>Price in years of income per adult. The dashed line is the threshold. Amber marks stress years after the clean-up rule. Isolated years above the threshold are not marked. In 2026 the ratio is at a record but sits just below the threshold, so no year is marked. The shaded band is the price control of 1942 to 1952, when the published price was set by regulation rather than by the market. Source: JST, ABS, OECD.</em></p>

Nothing after 1975 rises above the threshold on the income measure. In 2026 the ratio reached 7.62 years, a record, and the threshold reached 7.65. The ratio is 0.30 per cent below the threshold.

The rise that began in 1997 is the largest in the series so far. The 2026 reading is the latest point and may mark the peak. That reading is annualised from the quarters published at the time of writing.

| Rise         | Start | End  | Gain  | Change |
| ------------ | ----- | ---- | ----- | ------ |
| 1997 to 2026 | 3.98  | 7.62 | +3.64 | +92%   |
| 1873 to 1889 | 2.44  | 4.16 | +1.72 | +71%   |
| 1961 to 1974 | 3.12  | 4.03 | +0.91 | +29%   |
| 1987 to 1989 | 3.58  | 4.43 | +0.85 | +24%   |

<p><em>Years of income. Change is per cent. The 1949 to 1950 jump, from 2.26 to 4.62, is inside the price control window.</em></p>

## Dating the cycles

### The rule

A cycle runs from one peak to the next and contains two phases: a contraction from peak to trough, then an expansion from trough to the next peak. The amplitude of a contraction is the fall in real prices. The duration of a contraction is the number of years from peak to trough.

Peaks and troughs are dated on the real price series, meaning the nominal series divided by the consumer price index. A year is a peak when real prices are higher than in the two years either side, and a trough when they are lower. Peaks and troughs must alternate. When two peaks or two troughs appear in a row, the larger move from the preceding turning point is kept.

The price series is used unsmoothed. Shmygel and Hoesli show that applying a Hodrick-Prescott filter, a standard smoothing method, to their annual data reduces the number of detected cycles from thirty to seven, and raises the average duration from 8.6 years to 38.3 years. Run on this data, the same filter leaves one cycle of 37 years. Smoothing removes exactly the turning points a cycle study is trying to date, so the raw annual series is used wherever annual data exist.

### What the dating shows

Twenty cycles are dated between 1874 and 2022. Seventeen are usable. Three fall inside the wartime price control and are discarded, for reasons set out in the section on data limits.

<table>
  <thead>
    <tr>
      <th>Cycle</th>
      <th>Years</th>
      <th>Rise</th>
      <th>Fall</th>
      <th>First year fall</th>
      <th>Affordability stress</th>
    </tr>
  </thead>
  <tbody>
    <tr><td>1874 to 1882</td><td>8</td><td>+23.7</td><td>-14.6</td><td>-3.0</td><td>no</td></tr>
    <tr><td>1882 to 1889</td><td>7</td><td>+60.3</td><td>-6.2</td><td>-6.2</td><td>yes</td></tr>
    <tr><td>1889 to 1897</td><td>8</td><td>+30.0</td><td>-47.0</td><td>-13.0</td><td>yes</td></tr>
    <tr><td>1897 to 1901</td><td>4</td><td>+20.0</td><td>-10.9</td><td>-2.8</td><td>no</td></tr>
    <tr><td>1901 to 1908</td><td>7</td><td>+13.8</td><td>-13.0</td><td>-8.7</td><td>no</td></tr>
    <tr><td>1908 to 1913</td><td>5</td><td>+8.4</td><td>-3.4</td><td>-0.4</td><td>no</td></tr>
    <tr><td>1913 to 1923</td><td>10</td><td>+36.5</td><td>-12.1</td><td>-3.2</td><td>yes</td></tr>
    <tr><td>1923 to 1929</td><td>6</td><td>+5.6</td><td>-2.0</td><td>-0.9</td><td>yes</td></tr>
    <tr><td>1929 to 1937</td><td>8</td><td>+14.9</td><td>-23.3</td><td>-10.8</td><td>yes</td></tr>
    <tr><td>1960 to 1974</td><td>14</td><td>+92.5</td><td>-11.6</td><td>-11.6</td><td>yes</td></tr>
    <tr><td>1974 to 1981</td><td>7</td><td>+12.2</td><td>-9.8</td><td>-2.5</td><td>yes</td></tr>
    <tr><td>1981 to 1985</td><td>4</td><td>+11.1</td><td>-9.0</td><td>-4.8</td><td>no</td></tr>
    <tr><td>1985 to 1989</td><td>4</td><td>+32.4</td><td>-4.9</td><td>-1.7</td><td>no</td></tr>
    <tr><td>1989 to 1994</td><td>5</td><td>+4.2</td><td>-7.7</td><td>-5.3</td><td>no</td></tr>
    <tr><td>1994 to 2010</td><td>16</td><td>+123.1</td><td>-4.0</td><td>-2.8</td><td>no</td></tr>
    <tr><td>2010 to 2017</td><td>7</td><td>+31.6</td><td>-8.0</td><td>-5.8</td><td>no</td></tr>
    <tr><td>2017 to 2022</td><td>5</td><td>+19.3</td><td>-8.7</td><td>-3.3</td><td>no</td></tr>
    <tr class="summary-row"><td>Mean</td><td>7.4</td><td>+31.7</td><td>-11.5</td><td>-5.1</td><td>7 of 17</td></tr>
    <tr class="summary-row"><td>Median</td><td>7.0</td><td>+20.0</td><td>-9.0</td><td>-3.3</td><td></td></tr>
  </tbody>
</table>

<p><em>Cycles run from peak to peak. Real house price changes, meaning prices adjusted for inflation. Fall is peak to trough. Rise is trough to the next peak. First year fall is the change in the first year after the peak. The last column marks cycles containing at least one year of affordability stress. The last two rows summarise the seventeen cycles.</em></p>

<img src="/blog/images/housing-cycles.svg?v=2026-12-15a" alt="Real Australian house prices, 1870 to 2026, on a logarithmic scale, with peaks and troughs marked" width="900" />

<p><em>Mean dwelling price in 2025 dollars, logarithmic scale. Markers date peaks and troughs. The shaded band is the price control of 1942 to 1952, when the published price was set by regulation rather than by the market. Source: JST, ABS, OECD, RBA.</em></p>

The expansion and contraction phases average 4.4 and 2.9 years over the seventeen usable cycles. Rise and fall are skewed by two outliers, so in both columns the median is smaller in magnitude than the mean. The first year after a peak accounts for nearly half of the average total fall.

Rises are larger than falls: the mean rise is 31.7 per cent and the mean fall 11.5 per cent (Wilcoxon p=0.008). Expansions are longer in 8 of the 17 cycles (Wilcoxon p=0.38). Real prices ended the series 16 times higher than they began.

## Cycles with affordability stress

Seven of the seventeen usable cycles contain at least one year above the threshold.

| Measure              | Affordability stress | No affordability stress |
| -------------------- | -------------------- | ----------------------- |
| Cycles               | 7                    | 10                      |
| Mean duration        | 8.6 years            | 6.5 years               |
| Median duration      | 8 years              | 5 years                 |
| Mean rise            | +36.0%               | +28.8%                  |
| Median rise          | +30.0%               | +19.6%                  |
| Mean fall            | -16.0%               | -8.4%                   |
| Median fall          | -11.6%               | -8.3%                   |
| Mean first-year fall | -6.9%                | -3.9%                   |

In this sample, cycles with affordability stress last longer, with a median of eight years against five, and rise further, with a median of 30 per cent against 20. The median fall is -11.6 per cent against -8.3. The sample is small: seven cycles against ten.

Mann-Whitney tests compare the two distributions on each measure. The two-sided p values are 0.054 for duration, 0.54 for rise, 0.31 for fall and 0.26 for first-year fall. A p value is the chance of a gap this large if the two groups had the same distribution. None is below 0.05, so the gaps are consistent with chance.

The mean fall is twice as large, and nearly all of the gap comes from the two deepest contractions in the record: 1889 to 1895, where real prices fell 47 per cent after the Melbourne land boom, and 1929 to 1933, at 23 per cent. Remove both and the affordability stress group averages -8.3 per cent, close to the 8.4 per cent of the other ten. Given seven stress cycles in seventeen, the chance that the two deepest contractions both fall in the stress group is 15 per cent.

The Australian medians point the same way as the averages Shmygel and Hoesli report for Stockholm: cycles flagged by the price-to-income ratio have comparable post-peak falls and longer, larger expansions.

## Price-led and income-led stress

The price-to-income ratio can rise in two ways. Prices can rise faster than incomes, or incomes can fall while prices hold. The ratio looks the same either way, so the difference has to be measured.

For each episode, compare prices and income per adult from the year before it began to the year the price-to-income ratio peaked. The window measures the deterioration that produced the episode. Its length varies with how fast the episode peaked, between two and four years.

| Episode      | Window       | Prices | Income | Price-to-income | Route              |
| ------------ | ------------ | ------ | ------ | --------------- | ------------------ |
| 1887 to 1891 | 1886 to 1889 | +29.2% | +7.3%  | +20.4%          | price acceleration |
| 1920 to 1922 | 1919 to 1922 | +21.3% | +11.2% | +9.0%           | price acceleration |
| 1929 to 1932 | 1928 to 1932 | -30.7% | -34.9% | +6.6%           | income compression |
| 1973 to 1975 | 1972 to 1974 | +45.4% | +30.1% | +11.8%          | price acceleration |

<p><em>Nominal changes from the year before the episode to the year the price-to-income ratio peaked.</em></p>

The decomposition was also run with fixed windows of two, three and five years ending at the peak. They give the same routes.

Three episodes are price-led: the 1880s, the early 1920s and the 1970s. The Depression is the only income-led episode. Prices fell 30.7 per cent and income per adult fell 34.9 per cent, so the ratio rose while houses became cheaper.

The distinction matters for 2026. The ratio sits 0.30 per cent below its threshold. A fall in nominal income per adult of 0.3 per cent, with prices flat, would tip it over. So would a price rise of 0.3 per cent with incomes flat.

## The cycle without affordability stress

The 1994 to 2010 cycle is the longest and largest in the series: sixteen years, a real rise of 123 per cent, and the shallowest contraction on record at 4.0 per cent. It carries no affordability stress.

The 1960 to 1974 cycle, with a real rise of 92.5 per cent, does carry years of affordability stress.

The threshold is local, so it rises with the ratio. Through 1994 to 2010, the ratio rose, and the threshold rose with it, so the gap between them stayed small. Stress is the ratio rising clear of its threshold. The test therefore finds no stress.

## The rent check

Price to rent provides a second test. A dwelling earns rent, so its price can be judged against the income it produces. The ratio of price to rent measures value against the asset's own income rather than against wages.

Price to rent uses the net rental yield, which is available from 1901. A dwelling cost 30.6 years of net rent in 1901 and 72.1 years in 2025. The rent index for 2026 is not published, so this series ends a year before the price series. On this measure the affordability stress is current. Price to rent sits above its threshold from 2021 to 2025, which is the only affordability stress episode after 1974. Two earlier years, 1901 and 1957, sit above the threshold but are dropped by the clean-up rule.

<img src="/blog/images/housing-rent.svg?v=2026-12-15a" alt="Price to rent in years of net rent, with a rolling affordability threshold and years of affordability stress highlighted" width="900" />

<p><em>Price in years of net rent. The dashed line is the threshold. Amber marks stress years after the clean-up rule. Isolated years above the threshold are not marked. The shaded bands are the price control of 1942 to 1952, when prices were set by regulation, and the rent data break of 1959 to 1962, when the rent index changes basis. Source: JST, OECD.</em></p>

The two measures give different readings for the present. Income per adult has grown strongly since 2020, which keeps the price-to-income ratio near its threshold. Rents have grown more slowly than prices, which pushes the price-to-rent ratio above its threshold.

The two completed rent stress episodes, 1919 to 1923 and 1973 to 1974, both overlapped income stress and ended at a real price peak, in 1923 and 1974. The 2021 to 2025 episode is still in progress. It contains the 2022 peak and 2023 trough, with no income stress overlap so far. The three rent stress episodes, two of them complete, are too few for a significance test.

The yield is a modelled series, benchmarked to observed net yields and extended with rent and price indices. It is net of costs, so it sits below the gross yields quoted in listings. Shmygel and Hoesli treat their own rent series the same way, and for the same reason: the data cover fewer years than the price series.

## Robustness

The affordability test is re-run with windows of 20, 30, 40 and 50 years.

| Window | Affordability stress years | Episodes | Mean episode | Affordability stress cycles |
| ------ | -------------------------- | -------- | ------------ | --------------------------- |
| 20     | 16                         | 10       | 1.6 years    | 9                           |
| 30     | 13                         | 6        | 2.2 years    | 7                           |
| 40     | 12                         | 5        | 2.4 years    | 5                           |
| 50     | 15                         | 7        | 2.1 years    | 7                           |

The count moves between five and nine affordability stress cycles as the window changes. The mean episode is shortest at 20 years, at 1.6 years, and between 2.1 and 2.4 years at the longer windows. Affordability stress concentrates in the 1880s, the interwar years and the 1970s, and the period after 1990 stays clear on the income measure under every window.

## What the data cannot say

Two stretches of the record are flagged.

### The war years

From 1942 to 1952 the price series changes method twice. Stapledon estimated a pegged price for 1943 to 1949, and the 1950 observation is the first from the post-control sales series. The published price is flat for seven years and then rises 132 per cent in one year. One dated phase reports a 112.9 per cent rise in a single year, which is the release of the control rather than a market move. The three cycles that cross the window are discarded.

### The rent data break

From 1959 to 1962, the ABS did not publish a separate rent index, and the net yield jumps from 3.45 per cent in 1960 to 5.23 per cent in 1961 and back to 4.03 per cent in 1962. A yield does not move that far in a year, so the step comes from the source series rather than the rental market. Price to rent is built from the yield, so it is not assessed across those years. Rent controls distorted measured rents for longer still. Stapledon puts the understatement of rent growth at about 2.4 per cent a year between 1947 and 1966, or 55 per cent cumulatively.

### Other limits

Three further limits apply. The threshold is local, so a permanent shift in the ratio eventually stops registering as affordability stress. The thirty-year window is truncated at both ends of the sample, so the first and last fifteen years are computed from fewer observations than the interior. And the ratio is not a household affordability measure: it ignores interest rates, credit conditions, deposit requirements and the distribution of income.

The 2026 reading is annualised from the quarters published at the time of writing, not a full year.

## Conclusion

Over 156 years, Australian house prices have moved in cycles of seven to eight years, with rises larger than falls: the mean rise is 31.7 per cent and the mean fall 11.5 per cent. Seven of the seventeen usable cycles contain at least one year of affordability stress. The income measure has four stress episodes, in the 1880s, the early 1920s, the Depression, and the 1970s. Each sat at or just before a real price peak. The Depression was the only income-led episode. The other three came from prices rising faster than incomes. The two deepest contractions, 1889 to 1895 (-47 per cent) and 1929 to 1933 (-23 per cent), both occurred in cycles with affordability stress. Outside those two, the falls in stress cycles are like the falls in other cycles. The 1994 to 2010 boom was the largest in the series and carried no stress, because the local threshold rose with the ratio.

The threshold rises with the ratio, so it measures how far the ratio has moved above its own recent range. The current rise, from 1997, is the largest in the ratio's record. Price to income reached 7.62 years in 2026, a record, and sits 0.30 per cent below its threshold. Whether the ratio moves above the threshold is yet to be seen. Price to rent has been above its threshold from 2021 to 2025. The income measure has not shown stress since 1975. The rent measure is in stress, and its current episode contains the 2022 price peak and 2023 trough. The two earlier rent stress episodes, 1919 to 1923 and 1973 to 1974, both overlapped income stress and ended at a real price peak.

The framework dates the episodes in which affordability deteriorates quickly. The 2026 reading is the last point in the series, annualised from the quarters published at the time of writing, not a full year, and may mark the peak. Whether the rise continues or turns, and when, is outside the framework.

## Download the data

The files below are the data behind this article, generated from the sources described above.

- <a href="/blog/data/housing-cycles/annual.csv" download hx-boost="false">Annual series</a>: one row per year and one column per measure.
- <a href="/blog/data/housing-cycles/cycles.csv" download hx-boost="false">Cycles</a>: one row per complete cycle.
- <a href="/blog/data/housing-cycles/phases.csv" download hx-boost="false">Phases</a>: each cycle split into its expansion and contraction.
- <a href="/blog/data/housing-cycles/robustness.csv" download hx-boost="false">Robustness</a>: the affordability test under different window lengths.
- <a href="/blog/data/housing-cycles/readme/">Method notes</a>: sources, construction and limits.

The same measures are available as an interactive chart: [Housing Affordability](/tools/housing-affordability/). It is supplementary to this article, uses the same method and data, and can extend beyond the 2026 sample as new data are added.
