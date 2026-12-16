// Package housecycles assembles the long-run Australian housing series from the
// Jordà-Schularick-Taylor history and the latest ABS, OECD and RBA releases.
package housecycles

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/shanehull/shanehull.com/internal/data"
	"github.com/shanehull/shanehull.com/internal/xlsx"
)

const (
	startYear = 1870

	// The price series is flat by construction between 1943 and 1949 because
	// Stapledon estimated a pegged price, and 1950 is the first observation
	// from the post-control sales series. The gap is not interpretable across
	// this window, so it is reported as missing and excluded from the
	// dispersion used to standardise it.
	spliceFirst = 1942
	spliceLast  = 1952

	// The CPI rent series changed basis in 1959 and 1960, and rent controls
	// distort measured rents across the adjacent years. The price-to-rent gap
	// is reported as missing across the break.
	rentBreakFirst = 1959
	rentBreakLast  = 1962

	thresholdWindow = 30

	absANA     = "https://data.api.abs.gov.au/rest/data/ABS,ANA_AGG,1.0.0/M3.GPM.20.AUS.Q?format=jsondata&startPeriod=1959"
	absERP     = "https://data.api.abs.gov.au/rest/data/ABS,ERP_Q,1.0.0/1.3..AUS.Q?format=jsondata&startPeriod=2018"
	absDwell   = "https://data.api.abs.gov.au/rest/data/ABS,RES_DWELL_ST,1.0.0/all?format=jsondata&startPeriod=2020"
	absHistPop = "https://www.abs.gov.au/statistics/people/population/historical-population/2021/HPDC2.xlsx"
	oecdHPI    = "https://sdmx.oecd.org/public/rest/data/OECD.ECO.MPD,DSD_AN_HOUSE_PRICES@DF_HOUSE_PRICES,1.0/AUS.Q.HPI.?format=csvfile"
	oecdRPI    = "https://sdmx.oecd.org/public/rest/data/OECD.ECO.MPD,DSD_AN_HOUSE_PRICES@DF_HOUSE_PRICES,1.0/AUS.Q.RPI.?format=csvfile"
	rbaCPI     = "https://www.rba.gov.au/statistics/tables/csv/g1-data.csv"
)

// Output is the rendered CSV set for the published data files.
type Output struct {
	Annual     []byte
	Phases     []byte
	Cycles     []byte
	Robustness []byte
}

// Fetch loads the latest source releases and builds the annual series and
// derived cycle files. The JST history is the embedded snapshot.
func Fetch(ctx context.Context) (*Output, error) {
	jst, err := loadJST(data.JSTAustraliaCSV)
	if err != nil {
		return nil, err
	}
	f := newFetcher()
	if err := f.loadAll(ctx); err != nil {
		return nil, err
	}
	res, err := build(jst, f)
	if err != nil {
		return nil, err
	}
	annual, err := annualCSV(res.Rows)
	if err != nil {
		return nil, err
	}
	phases, err := phasesCSV(res.Phases)
	if err != nil {
		return nil, err
	}
	cycles, err := cyclesCSV(res.Cycles)
	if err != nil {
		return nil, err
	}
	robustness, err := robustnessCSV(res.Robustness)
	if err != nil {
		return nil, err
	}
	return &Output{
		Annual:     annual,
		Phases:     phases,
		Cycles:     cycles,
		Robustness: robustness,
	}, nil
}

// ---------------------------------------------------------------- source data

// annual is a year-indexed series.
type annual map[int]float64

func (a annual) at(y int) (float64, bool) {
	v, ok := a[y]
	return v, ok
}

func (a annual) growth(y int) (float64, bool) {
	cur, ok1 := a[y]
	prev, ok2 := a[y-1]
	if !ok1 || !ok2 || prev == 0 {
		return 0, false
	}
	return cur / prev, true
}

type fetcher struct {
	client *http.Client

	gdp   annual // nominal GDP, $ million, calendar year
	pop   annual // estimated resident population, thousands, June
	share annual // adults 20+ as a share of population
	hist  annual // historical adult share, 1901-2021
	dwell annual // mean residential dwelling price, dollars, calendar year
	hpi   annual // OECD nominal house price index
	rpi   annual // OECD rent price index
	cpi   annual // RBA consumer price index
}

func newFetcher() *fetcher {
	return &fetcher{client: &http.Client{Timeout: 90 * time.Second}}
}

func (f *fetcher) loadAll(ctx context.Context) error {
	tasks := []struct {
		name string
		run  func(context.Context) error
	}{
		{"abs gdp", func(ctx context.Context) error {
			v, err := f.absGDP(ctx)
			f.gdp = v
			return err
		}},
		{"abs population", func(ctx context.Context) error {
			pop, share, err := f.absPopulation(ctx)
			f.pop, f.share = pop, share
			return err
		}},
		{"abs historical population", func(ctx context.Context) error {
			v, err := f.absHistoricalShare(ctx)
			f.hist = v
			return err
		}},
		{"abs dwellings", func(ctx context.Context) error {
			v, err := f.absDwellings(ctx)
			f.dwell = v
			return err
		}},
		{"oecd hpi", func(ctx context.Context) error {
			v, err := f.oecd(ctx, oecdHPI)
			f.hpi = v
			return err
		}},
		{"oecd rpi", func(ctx context.Context) error {
			v, err := f.oecd(ctx, oecdRPI)
			f.rpi = v
			return err
		}},
		{"rba cpi", func(ctx context.Context) error {
			v, err := f.rbaCPI(ctx)
			f.cpi = v
			return err
		}},
	}

	errs := make([]error, len(tasks))
	var wg sync.WaitGroup
	for i, task := range tasks {
		wg.Add(1)
		go func(i int, task struct {
			name string
			run  func(context.Context) error
		}) {
			defer wg.Done()
			if err := task.run(ctx); err != nil {
				errs[i] = fmt.Errorf("%s: %w", task.name, err)
			}
		}(i, task)
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}

func (f *fetcher) get(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; shanehull.com research build)")
	resp, err := f.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: status %d", url, resp.StatusCode)
	}
	return io.ReadAll(resp.Body)
}

// sdmx is the subset of the SDMX-JSON data message this build needs.
type sdmx struct {
	Data struct {
		DataSets []struct {
			Series map[string]struct {
				Observations map[string][]float64 `json:"observations"`
			} `json:"series"`
		} `json:"dataSets"`
		Structure struct {
			Dimensions struct {
				Series      []sdmxDim `json:"series"`
				Observation []sdmxDim `json:"observation"`
			} `json:"dimensions"`
		} `json:"structure"`
	} `json:"data"`
}

type sdmxDim struct {
	ID     string `json:"id"`
	Values []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"values"`
}

func parseSDMX(body []byte) (*sdmx, error) {
	var d sdmx
	if err := json.Unmarshal(body, &d); err != nil {
		return nil, err
	}
	if len(d.Data.DataSets) == 0 {
		return nil, fmt.Errorf("no data sets")
	}
	return &d, nil
}

// calendarYear turns a quarterly flow series into calendar years. A year with
// four quarters is the mean times four; a partial year is annualised the same
// way. Levels and indices use calendarYearMean instead.
func calendarYear(q map[string]float64, minQuarters int) annual {
	sum := map[int]float64{}
	n := map[int]int{}
	for p, v := range q {
		y, err := strconv.Atoi(p[:4])
		if err != nil {
			continue
		}
		sum[y] += v
		n[y]++
	}
	out := annual{}
	for y, c := range n {
		if c >= minQuarters {
			out[y] = sum[y] / float64(c) * 4
		}
	}
	return out
}

// calendarYearMean turns a quarterly level or index into calendar years by
// averaging the observations within each year.
func calendarYearMean(q map[string]float64, minQuarters int) annual {
	sum := map[int]float64{}
	n := map[int]int{}
	for p, v := range q {
		y, err := strconv.Atoi(p[:4])
		if err != nil {
			continue
		}
		sum[y] += v
		n[y]++
	}
	out := annual{}
	for y, c := range n {
		if c >= minQuarters {
			out[y] = sum[y] / float64(c)
		}
	}
	return out
}

func (f *fetcher) absGDP(ctx context.Context) (annual, error) {
	body, err := f.get(ctx, absANA)
	if err != nil {
		return nil, err
	}
	d, err := parseSDMX(body)
	if err != nil {
		return nil, err
	}
	periods := d.Data.Structure.Dimensions.Observation[0].Values
	q := map[string]float64{}
	for _, s := range d.Data.DataSets[0].Series {
		for i, obs := range s.Observations {
			idx, err := strconv.Atoi(i)
			if err != nil || len(obs) == 0 {
				continue
			}
			q[periods[idx].ID] = obs[0]
		}
	}
	return calendarYear(q, 3), nil
}

func (f *fetcher) absPopulation(ctx context.Context) (annual, annual, error) {
	body, err := f.get(ctx, absERP)
	if err != nil {
		return nil, nil, err
	}
	d, err := parseSDMX(body)
	if err != nil {
		return nil, nil, err
	}
	dims := d.Data.Structure.Dimensions.Series
	ageDim, sexDim := -1, -1
	for i, dim := range dims {
		switch dim.ID {
		case "AGE":
			ageDim = i
		case "SEX":
			sexDim = i
		}
	}
	if ageDim < 0 || sexDim < 0 {
		return nil, nil, fmt.Errorf("unexpected dimensions")
	}
	bands := map[string]bool{
		"A20": true, "A25": true, "A30": true, "A35": true, "A40": true, "A45": true,
		"A50": true, "A55": true, "A60": true, "A65": true, "A70": true, "A75": true,
		"A80": true, "8599": true,
	}
	periods := d.Data.Structure.Dimensions.Observation[0].Values
	qAdult := map[string]float64{}
	qTotal := map[string]float64{}
	for key, s := range d.Data.DataSets[0].Series {
		parts := strings.Split(key, ":")
		if len(parts) <= ageDim {
			continue
		}
		ai, err := strconv.Atoi(parts[ageDim])
		if err != nil || ai >= len(dims[ageDim].Values) {
			continue
		}
		age := dims[ageDim].Values[ai].ID
		for i, obs := range s.Observations {
			idx, err := strconv.Atoi(i)
			if err != nil || len(obs) == 0 {
				continue
			}
			p := periods[idx].ID
			switch {
			case age == "TOT":
				qTotal[p] = obs[0]
			case bands[age]:
				qAdult[p] += obs[0]
			}
		}
	}
	// ERP is quarterly population; take the June quarter as the year's level,
	// or the latest available quarter for an incomplete year.
	years := map[int]bool{}
	for p := range qTotal {
		if len(p) < 4 {
			continue
		}
		if y, err := strconv.Atoi(p[:4]); err == nil {
			years[y] = true
		}
	}
	pop := annual{}
	share := annual{}
	for y := range years {
		for _, p := range []string{
			fmt.Sprintf("%d-Q2", y),
			fmt.Sprintf("%d-Q4", y),
			fmt.Sprintf("%d-Q3", y),
			fmt.Sprintf("%d-Q1", y),
		} {
			total, ok := qTotal[p]
			if !ok || total == 0 {
				continue
			}
			pop[y] = total / 1000.0 // thousands
			share[y] = qAdult[p] / total
			break
		}
	}
	return pop, share, nil
}

func (f *fetcher) absHistoricalShare(ctx context.Context) (annual, error) {
	body, err := f.get(ctx, absHistPop)
	if err != nil {
		return nil, err
	}
	sheets, err := xlsx.Read(body)
	if err != nil {
		return nil, err
	}
	rows, ok := sheets["Table 1"]
	if !ok {
		return nil, fmt.Errorf("table 1 not found")
	}
	header := -1
	for i, r := range rows {
		joined := strings.Join(r, " ")
		if strings.Contains(joined, "Sex") && strings.Contains(joined, "Age") {
			header = i
			break
		}
	}
	if header < 0 {
		return nil, fmt.Errorf("header row not found")
	}
	yearCol := map[int]int{}
	for col, cell := range rows[header] {
		y, err := strconv.Atoi(strings.TrimSpace(cell))
		if err == nil && y >= 1901 && y <= 2021 {
			yearCol[y] = col
		}
	}
	if len(yearCol) < 10 {
		return nil, fmt.Errorf("unexpected year columns: %d", len(yearCol))
	}
	bands := map[string]bool{
		"20-24": true, "25-29": true, "30-34": true, "35-39": true, "40-44": true,
		"45-49": true, "50-54": true, "55-59": true, "60-64": true, "65-69": true,
		"70-74": true, "75-79": true, "80-84": true, "85 and over": true,
	}
	adult := map[int]float64{}
	total := map[int]float64{}
	for _, r := range rows[header+1:] {
		if len(r) < 2 || strings.TrimSpace(r[0]) != "Person" {
			continue
		}
		age := strings.TrimSpace(r[1])
		for y, col := range yearCol {
			if col >= len(r) {
				continue
			}
			v, err := strconv.ParseFloat(strings.TrimSpace(r[col]), 64)
			if err != nil {
				continue
			}
			switch {
			case age == "Total":
				total[y] = v
			case bands[age]:
				adult[y] += v
			}
		}
	}
	share := annual{}
	for y, a := range adult {
		if total[y] > 0 {
			share[y] = a / total[y]
		}
	}
	if len(share) < 50 {
		return nil, fmt.Errorf("too few historical share observations: %d", len(share))
	}
	return share, nil
}

func (f *fetcher) absDwellings(ctx context.Context) (annual, error) {
	body, err := f.get(ctx, absDwell)
	if err != nil {
		return nil, err
	}
	d, err := parseSDMX(body)
	if err != nil {
		return nil, err
	}
	dims := d.Data.Structure.Dimensions.Series
	measureDim, regionDim := -1, -1
	for i, dim := range dims {
		switch dim.ID {
		case "MEASURE":
			measureDim = i
		case "REGION":
			regionDim = i
		}
	}
	if measureDim < 0 || regionDim < 0 {
		return nil, fmt.Errorf("unexpected dimensions")
	}
	periods := d.Data.Structure.Dimensions.Observation[0].Values
	q := map[string]float64{}
	for key, s := range d.Data.DataSets[0].Series {
		parts := strings.Split(key, ":")
		if len(parts) <= measureDim || len(parts) <= regionDim {
			continue
		}
		mi, err1 := strconv.Atoi(parts[measureDim])
		ri, err2 := strconv.Atoi(parts[regionDim])
		if err1 != nil || err2 != nil {
			continue
		}
		// MEASURE 5 is the mean price of residential dwellings, REGION AUS.
		if dims[measureDim].Values[mi].ID != "5" || dims[regionDim].Values[ri].ID != "AUS" {
			continue
		}
		for i, obs := range s.Observations {
			idx, err := strconv.Atoi(i)
			if err != nil || len(obs) == 0 {
				continue
			}
			q[periods[idx].ID] = obs[0] * 1000 // $'000 to dollars
		}
	}
	if len(q) == 0 {
		return nil, fmt.Errorf("mean dwelling price not found")
	}
	return calendarYearMean(q, 4), nil
}

func (f *fetcher) oecd(ctx context.Context, url string) (annual, error) {
	body, err := f.get(ctx, url)
	if err != nil {
		return nil, err
	}
	r := csv.NewReader(strings.NewReader(string(body)))
	r.FieldsPerRecord = -1
	records, err := r.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(records) < 2 {
		return nil, fmt.Errorf("no rows")
	}
	periodCol, valueCol := -1, -1
	for i, h := range records[0] {
		switch strings.TrimSpace(h) {
		case "TIME_PERIOD":
			periodCol = i
		case "OBS_VALUE":
			valueCol = i
		}
	}
	if periodCol < 0 || valueCol < 0 {
		return nil, fmt.Errorf("unexpected header")
	}
	sum := map[int]float64{}
	n := map[int]int{}
	for _, rec := range records[1:] {
		if periodCol >= len(rec) || valueCol >= len(rec) {
			continue
		}
		v, err := strconv.ParseFloat(strings.TrimSpace(rec[valueCol]), 64)
		if err != nil {
			continue
		}
		y, err := strconv.Atoi(strings.TrimSpace(rec[periodCol])[:4])
		if err != nil {
			continue
		}
		sum[y] += v
		n[y]++
	}
	out := annual{}
	for y, c := range n {
		out[y] = sum[y] / float64(c)
	}
	return out, nil
}

func (f *fetcher) rbaCPI(ctx context.Context) (annual, error) {
	body, err := f.get(ctx, rbaCPI)
	if err != nil {
		return nil, err
	}
	r := csv.NewReader(strings.NewReader(strings.TrimPrefix(string(body), "\ufeff")))
	r.FieldsPerRecord = -1
	records, err := r.ReadAll()
	if err != nil {
		return nil, err
	}
	q := map[string]float64{}
	for _, rec := range records {
		if len(rec) < 2 {
			continue
		}
		t, err := time.Parse("02/01/2006", strings.TrimSpace(rec[0]))
		if err != nil {
			continue
		}
		v, err := strconv.ParseFloat(strings.TrimSpace(rec[1]), 64)
		if err != nil {
			continue
		}
		q[fmt.Sprintf("%d-Q%d", t.Year(), (int(t.Month())-1)/3+1)] = v
	}
	if len(q) < 100 {
		return nil, fmt.Errorf("too few CPI observations: %d", len(q))
	}
	return calendarYearMean(q, 3), nil
}

// --------------------------------------------------------------------- build

type row struct {
	Year          int
	PriceNominal  float64
	PriceReal     float64
	Income        float64
	PTI           float64
	Yield         float64
	PTR           float64
	PTIThreshold  float64
	PTIStress     float64
	RealPeak      float64
	RealTrough    float64
	PTRThreshold  float64
	PTRStress     float64
	CPI           float64
	GDP           float64
	Population    float64
	Adults        float64
	AdultShare    float64
	HousePriceIdx float64
	Splice        int
	RentBreak     int
}

type result struct {
	Rows       []row
	Phases     []phase
	Cycles     []cycleRow
	Robustness []robustRow
}

type input struct {
	year                 int
	hpnom, cpi, gdp, pop float64
	rentYield            float64
}

func loadJST(raw []byte) (map[int]input, error) {
	r := csv.NewReader(bytes.NewReader(raw))
	records, err := r.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(records) < 2 {
		return nil, fmt.Errorf("jst snapshot: no rows")
	}
	idx := map[string]int{}
	for i, h := range records[0] {
		idx[strings.TrimSpace(h)] = i
	}
	out := map[int]input{}
	for _, rec := range records[1:] {
		num := func(name string) float64 {
			i, ok := idx[name]
			if !ok || i >= len(rec) {
				return 0
			}
			v, _ := strconv.ParseFloat(strings.TrimSpace(rec[i]), 64)
			return v
		}
		y := int(num("year"))
		if y == 0 {
			continue
		}
		out[y] = input{
			year:      y,
			hpnom:     num("hpnom"),
			cpi:       num("cpi"),
			gdp:       num("gdp"),
			pop:       num("pop"),
			rentYield: num("housing_rent_yd"),
		}
	}
	if len(out) < 100 {
		return nil, fmt.Errorf("jst snapshot: too few rows")
	}
	return out, nil
}

// latestCommonYear returns the most recent year for which all the current
// sources have data. A partial year enters once three quarters are available
// for the flow and index series and a population quarter exists.
func latestCommonYear(f *fetcher) int {
	latest := func(m annual) int {
		maxYear := 0
		for y, v := range m {
			if v != 0 && y > maxYear {
				maxYear = y
			}
		}
		return maxYear
	}
	end := latest(f.gdp)
	for _, m := range []annual{f.hpi, f.cpi, f.pop, f.share} {
		if y := latest(m); y < end {
			end = y
		}
	}
	return end
}

func build(jst map[int]input, f *fetcher) (result, error) {
	endYear := latestCommonYear(f)
	if endYear < startYear {
		return result{}, fmt.Errorf("no usable years")
	}
	years := make([]int, 0, endYear-startYear+1)
	for y := startYear; y <= endYear; y++ {
		years = append(years, y)
	}

	// Adult share: flat before the first ABS observation, interpolated between
	// the decennial census years, ERP thereafter.
	share := map[int]float64{}
	histYears := make([]int, 0, len(f.hist))
	for y := range f.hist {
		histYears = append(histYears, y)
	}
	sort.Ints(histYears)
	first := histYears[0]
	if first > startYear {
		for y := startYear; y < first; y++ {
			share[y] = f.hist[first]
		}
	}
	for i, y := range histYears {
		share[y] = f.hist[y]
		if i+1 < len(histYears) {
			next := histYears[i+1]
			for gap := y + 1; gap < next; gap++ {
				// Linear interpolation between census observations.
				frac := float64(gap-y) / float64(next-y)
				share[gap] = f.hist[y] + frac*(f.hist[next]-f.hist[y])
			}
		}
	}
	for y := range f.share {
		if y >= 2021 {
			share[y] = f.share[y]
		}
	}

	// Population: JST through 2020, then ERP growth.
	pop := map[int]float64{}
	for y := 1870; y <= 2020; y++ {
		if v, ok := jst[y]; ok {
			pop[y] = v.pop
		}
	}
	for y := 2021; y <= endYear; y++ {
		cur, ok1 := f.pop.at(y)
		prev, ok2 := f.pop.at(y - 1)
		if !ok1 || !ok2 || prev == 0 {
			pop[y] = pop[y-1]
			continue
		}
		pop[y] = pop[y-1] * (cur / prev)
	}

	// Nominal GDP: JST through 2020, then ABS growth.
	gdp := map[int]float64{}
	for y := 1870; y <= 2020; y++ {
		if v, ok := jst[y]; ok {
			gdp[y] = v.gdp
		}
	}
	for y := 2021; y <= endYear; y++ {
		g, ok := f.gdp.growth(y)
		if !ok {
			gdp[y] = gdp[y-1]
			continue
		}
		gdp[y] = gdp[y-1] * g
	}

	// House price index: JST through 2020, then OECD growth.
	hpi := map[int]float64{}
	for y := 1870; y <= 2020; y++ {
		if v, ok := jst[y]; ok {
			hpi[y] = v.hpnom
		}
	}
	for y := 2021; y <= endYear; y++ {
		g, ok := f.hpi.growth(y)
		if !ok {
			hpi[y] = hpi[y-1]
			continue
		}
		hpi[y] = hpi[y-1] * g
	}

	// Consumer prices: JST through 2020, then RBA growth.
	cpi := map[int]float64{}
	for y := 1870; y <= 2020; y++ {
		if v, ok := jst[y]; ok {
			cpi[y] = v.cpi
		}
	}
	for y := 2021; y <= endYear; y++ {
		g, ok := f.cpi.growth(y)
		if !ok {
			cpi[y] = cpi[y-1]
			continue
		}
		cpi[y] = cpi[y-1] * g
	}

	// Anchor the index to the latest complete mean dwelling price. The ABS
	// series only yields a year with four quarters, so a partial current year
	// does not qualify.
	anchorYear := 0
	for y := range f.dwell {
		if y > anchorYear {
			anchorYear = y
		}
	}
	anchor, ok := f.dwell.at(anchorYear)
	if anchorYear == 0 || !ok {
		return result{}, fmt.Errorf("no mean dwelling price")
	}
	anchorHPI, ok := hpi[anchorYear]
	if !ok {
		return result{}, fmt.Errorf("no house price index for %d", anchorYear)
	}
	price := map[int]float64{}
	for _, y := range years {
		price[y] = anchor * hpi[y] / anchorHPI
	}

	// Gross rental yield: JST through 2020, then the OECD rent to price ratio
	// calibrated to the 2020 JST yield.
	yield := map[int]float64{}
	for _, y := range years {
		if v, ok := jst[y]; ok && v.rentYield > 0 {
			yield[y] = v.rentYield * 100
		}
	}
	if r20, ok := f.rpi.at(2020); ok {
		if h20, ok := f.hpi.at(2020); ok && r20 > 0 {
			k := yield[2020] / (r20 / h20)
			for y := 2021; y <= endYear; y++ {
				r, okR := f.rpi.at(y)
				h, okH := f.hpi.at(y)
				if okR && okH && h > 0 {
					yield[y] = k * r / h
				}
			}
		}
	}

	// Price to income in years, and the trend deviation.
	pti := map[int]float64{}
	income := map[int]float64{}
	for _, y := range years {
		adults := pop[y] * share[y] * 1000 // persons
		if adults <= 0 {
			return result{}, fmt.Errorf("%d: no adult population", y)
		}
		income[y] = gdp[y] * 1e6 / adults
		pti[y] = price[y] / income[y]
	}

	// Price to rent, in years of net rent. JST's rent yield is a net yield
	// benchmarked to IPD and extrapolated with the rent and price indices, so
	// it is not the gross measure used by the short-run tools. The rent index
	// has its own break in 1959 and 1960, where the CPI rent series changed.
	ptrYears := make([]int, 0, len(years))
	ptrVals := make([]float64, 0, len(years))
	for _, y := range years {
		if v, ok := yield[y]; ok && v > 0 {
			ptrYears = append(ptrYears, y)
			ptrVals = append(ptrVals, 100/v)
		}
	}
	if len(ptrVals) < 50 {
		return result{}, fmt.Errorf("too few rent observations: %d", len(ptrVals))
	}
	ptrIndex := make(map[int]int, len(ptrYears))
	for i, y := range ptrYears {
		ptrIndex[y] = i
	}

	// Affordability stress, following Shmygel and Hoesli (2025): a Huber
	// moving average plus one standard deviation of the same centred 30-year
	// window. A ratio above the threshold is a stress year.
	ptiVals := make([]float64, len(years))
	for i, y := range years {
		ptiVals[i] = pti[y]
	}
	ptiThreshold, ptiStress := affordabilityThreshold(ptiVals, thresholdWindow)
	ptrThreshold, ptrStress := affordabilityThreshold(ptrVals, thresholdWindow)
	ptrThresholdByYear := make(map[int]float64, len(ptrYears))
	ptrStressByYear := make(map[int]float64, len(ptrYears))
	for i, y := range ptrYears {
		ptrThresholdByYear[y] = ptrThreshold[i]
		ptrStressByYear[y] = ptrStress[i]
	}

	cpiAnchor := cpi[anchorYear]
	realPrices := make([]float64, len(years))
	for i, y := range years {
		realPrices[i] = price[y] * cpiAnchor / cpi[y]
	}
	points := findTurningPoints(years, realPrices)
	peakAt := make(map[int]bool, len(points))
	troughAt := make(map[int]bool, len(points))
	for _, p := range points {
		if p.Kind == "P" {
			peakAt[p.Year] = true
		} else {
			troughAt[p.Year] = true
		}
	}
	out := make([]row, 0, len(years))
	for i, y := range years {
		r := row{
			Year:          y,
			PriceNominal:  price[y],
			PriceReal:     price[y] * cpiAnchor / cpi[y],
			Income:        income[y],
			PTI:           pti[y],
			Yield:         math.NaN(),
			CPI:           cpi[y],
			GDP:           gdp[y],
			Population:    pop[y],
			Adults:        pop[y] * share[y],
			AdultShare:    share[y],
			HousePriceIdx: hpi[y],
		}
		if v, ok := yield[y]; ok {
			r.Yield = v
		}
		if idx, ok := ptrIndex[y]; ok {
			r.PTR = ptrVals[idx]
		} else {
			r.PTR = math.NaN()
		}
		if y >= rentBreakFirst && y <= rentBreakLast {
			r.RentBreak = 1
		}
		if y >= spliceFirst && y <= spliceLast {
			r.Splice = 1
		}
		r.PTIThreshold = ptiThreshold[i]
		r.PTIStress = ptiStress[i]
		r.RealPeak = math.NaN()
		r.RealTrough = math.NaN()
		if peakAt[y] {
			r.RealPeak = realPrices[i]
		}
		if troughAt[y] {
			r.RealTrough = realPrices[i]
		}
		if v, ok := ptrThresholdByYear[y]; ok {
			r.PTRThreshold = v
			r.PTRStress = ptrStressByYear[y]
		} else {
			r.PTRThreshold = math.NaN()
			r.PTRStress = math.NaN()
		}
		if r.Splice == 1 {
			r.PTIStress = math.NaN()
			r.PTRStress = math.NaN()
			// Turning points inside the control window are artefacts of the
			// change of price series, so they are not plotted.
			r.RealPeak = math.NaN()
			r.RealTrough = math.NaN()
		}
		if r.RentBreak == 1 {
			r.PTRStress = math.NaN()
		}
		out = append(out, r)
	}
	stressByYear := make(map[int]float64, len(years))
	for _, r := range out {
		stressByYear[r.Year] = r.PTIStress
	}
	phases := buildPhases(points, stressByYear, spliceFirst, spliceLast)
	cycles := buildCycles(years, realPrices, points, stressByYear, spliceFirst, spliceLast)
	robust := windowRobustness(ptiVals, years, cycles, spliceFirst, spliceLast)

	return result{Rows: out, Phases: phases, Cycles: cycles, Robustness: robust}, nil
}

func annualCSV(rows []row) ([]byte, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)

	header := []string{
		"date", "price_nominal", "price_real", "price_real_peak", "price_real_trough", "income_per_adult",
		"pti_years", "pti_threshold", "pti_stress", "yield_net", "ptr_years", "ptr_threshold", "ptr_stress",
		"cpi", "gdp_nominal", "population", "adults", "adult_share",
		"house_price_index", "splice", "rent_break",
	}
	if err := w.Write(header); err != nil {
		return nil, err
	}
	fmtNum := func(v float64, places int) string {
		if math.IsNaN(v) {
			return ""
		}
		return strconv.FormatFloat(v, 'f', places, 64)
	}
	fmtFlag := func(v float64) string {
		if math.IsNaN(v) {
			return ""
		}
		if v == 1 {
			return "1"
		}
		return "0"
	}
	for _, r := range rows {
		rec := []string{
			fmt.Sprintf("%d-01-01", r.Year),
			fmtNum(r.PriceNominal, 0),
			fmtNum(r.PriceReal, 0),
			fmtNum(r.RealPeak, 0),
			fmtNum(r.RealTrough, 0),
			fmtNum(r.Income, 0),
			fmtNum(r.PTI, 3),
			fmtNum(r.PTIThreshold, 3),
			fmtFlag(r.PTIStress),
			fmtNum(r.Yield, 3),
			fmtNum(r.PTR, 3),
			fmtNum(r.PTRThreshold, 3),
			fmtFlag(r.PTRStress),
			fmtNum(r.CPI, 3),
			fmtNum(r.GDP, 1),
			fmtNum(r.Population, 1),
			fmtNum(r.Adults, 1),
			fmtNum(r.AdultShare, 4),
			fmtNum(r.HousePriceIdx, 3),
			strconv.Itoa(r.Splice),
			strconv.Itoa(r.RentBreak),
		}
		if err := w.Write(rec); err != nil {
			return nil, err
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
