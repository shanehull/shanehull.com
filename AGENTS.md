# Agents Guidelines for This Repository

## Stylesheet Architecture

### Overview

- **`assets/scss/style.scss`** - All site styles (loaded on every page) ~25 KiB
  - Contains color and theme variables at the top
  - Imports tool-specific styles and fonts

### File Structure

```
assets/scss/
  _fonts.scss              ← Font declarations
  style.scss               ← Main stylesheet with variables at top
  tools/
    _calculator.scss       ← Imported by style.scss
    _chart-tools.scss      ← Imported by style.scss
    _options-pnl.scss      ← Imported by style.scss
    _list.scss             ← Imported by style.scss
```

### Color Variables

Defined at the top of `style.scss`:

- Light mode: `$light-background`, `$light-text`, `$light-icon`
- Dark mode: `$dark-background`, `$dark-text`, `$dark-icon`
- Buttons: `$button-color-dark`, `$button-color-light`

### When Creating New Tool Styles

1. Create `assets/scss/tools/_newtool.scss`
2. Import it in `assets/scss/style.scss`
3. Use color variables (defined in style.scss)
4. Follow dark mode pattern: `@media (prefers-color-scheme: dark) { ... }`

---

## Standard Operating Procedure for Calculators

This document outlines the strict architecture for creating new interactive calculators in this Hugo project. All new tools **must** follow this pattern to ensure consistency, correct styling, and URL shareability.

### 1. File Structure

Each calculator requires exactly four files in these specific locations:

1.  **Content:** `content/tools/[tool-name].md` (Defines metadata & URL)
2.  **Layout:** `layouts/tools/[tool-name].html` (The HTML structure)
3.  **Logic:** `assets/js/[tool-name].js` (The math, interaction, and shareable logic)
4.  **Style:** `assets/scss/tools/_calculator.scss` (Shared styles - rarely needs editing)

---

### 2. Step-by-Step Implementation Guide

#### Step 1: Create the Content File

**File:** `content/tools/[tool-name].md`
This defines the page title, description, and layout link.

```markdown
---
title: "Tool Name"
description: "A short, punchy description of what this tool calculates."
type: "tools/[tool-name]"
layout: "tools/[tool-name]"
tool_type: "calculator"
---

#### Instructions

(Optional) Markdown content here appears below the calculator as a user guide.
```

#### Step 2: Create the Layout (HTML)

**File:** `layouts/tools/[tool-name].html`
**Critical:** Use the standard CSS classes (`calculator-wrapper`, `calculator-row`, `calculator-field`) to inherit the site's theme automatically.

**Layout structure:**

1. `<h1>{{ .Title }}</h1>` – Page title only
2. `<div class="tool-instructions">{{ .Content }}</div>` – Instructions from markdown
3. `<div class="calculator-wrapper">` – Calculator container
4. Sticky header with results
5. Calculator body with inputs

**Sticky header structure:**

- Use `calculator-stats-grid` with `calculator-stat-item` for secondary metrics
- Use `calculator-main-display` for primary result with optional `upside-badge` for status

```html
{{ define "main" }}
<main class="container">
  <h1>{{ .Title }}</h1>
  <div class="tool-instructions">{{ .Content }}</div>

  <div class="calculator-wrapper">
    <div class="calculator-sticky-header">
      <div class="calculator-stats-grid">
        <div class="calculator-stat-item">
          <span class="label">Secondary Metric</span>
          <span id="outSecondary" class="val">$0.00</span>
        </div>
      </div>
      <div class="calculator-main-display">
        <span class="label">Primary Result</span>
        <h1 id="outResult">$0.00</h1>
        <div id="outStatus" class="upside-badge">0%</div>
      </div>
    </div>

    <div class="calculator-body">
      <h3 class="calculator-section-head">Input Section Name</h3>

      <div class="calculator-row">
        <div class="calculator-field">
          <label>Input Label ($)</label>
          <input type="number" id="input1" value="100" />
        </div>
        <div class="calculator-field">
          <label>Input Label (%)</label>
          <input type="number" id="input2" value="5" />
        </div>
      </div>
    </div>
  </div>

  <br />
  <div class="tool-instructions">{{ .Content }}</div>
  <br />
  <hr />
  <br />
  <div class="center-items">
    <a href="/tools/" class="unchanging-link back-link"><- back to tools</a>
  </div>
</main>

{{ $shareable := resources.Get "js/shareable.js" | minify | fingerprint "sha384"
}}
<script
  src="{{ $shareable.RelPermalink }}"
  integrity="{{ $shareable.Data.Integrity }}"
  defer
></script>

{{ $script := resources.Get "js/[tool-name].js" | minify | fingerprint "sha384"
}}
<script
  src="{{ $script.RelPermalink }}"
  integrity="{{ $script.Data.Integrity }}"
  defer
></script>
{{ end }}
```

#### Step 3: Create the Logic (JavaScript)

**File:** `assets/js/[tool-name].js`
**Requirement:** Must include the Universal Loader pattern to handle URL parameters and navigation states.

```javascript
/**
 * Main Calculation Function
 * Triggers on every input change
 */
function calculateMyTool() {
  // 1. Get Inputs (Use parseFloat || 0 for safety)
  const val1 = parseFloat(document.getElementById("input1").value) || 0;
  const val2 = parseFloat(document.getElementById("input2").value) || 0;

  // 2. Perform Math
  const result = val1 * (val2 / 100);

  // 3. Update UI
  const outResult = document.getElementById("outResult");
  outResult.innerText = formatCurrency(result);

  // Optional: Conditional Formatting (Red for negative, standard for positive)
  if (result < 0) {
    outResult.style.color = "#ef4444";
  } else {
    outResult.style.color = ""; // Resets to theme default (White/Grey)
  }
}

// Helper: Currency Formatting
function formatCurrency(num) {
  return (
    "$" +
    num.toLocaleString(undefined, {
      minimumFractionDigits: 2,
      maximumFractionDigits: 2,
    })
  );
}

/**
 * Universal Initialization Pattern
 * Handles:
 * 1. Hard Refresh (DOMContentLoaded)
 * 2. Soft Navigation (Turbo/HTMX)
 * 3. URL Parameter Sharing (shareable.js)
 */
function initMyTool() {
  // Safety check: specific ID for this tool to prevent errors on other pages
  if (!document.getElementById("input1")) return;

  // 1. Attach event listeners (CSP-compliant, no inline handlers)
  document.getElementById("input1").addEventListener("input", calculateMyTool);
  document.getElementById("input2").addEventListener("input", calculateMyTool);

  // 2. Run Defaults
  calculateMyTool();

  // 3. Enable URL Sharing (if helper exists)
  if (typeof makeShareable === "function") {
    makeShareable(calculateMyTool);
  }
}

// Loader Logic (Handles both refresh and navigation)
if (document.readyState === "loading") {
  document.addEventListener("DOMContentLoaded", initMyTool);
} else {
  initMyTool();
}
```

---

### 3. Style Guidelines (SCSS)

**File:** `assets/scss/tools/_calculator.scss`

Do not write new CSS unless absolutely necessary. Use these existing classes:

- **Wrapper:** `.calculator-wrapper` (Handles dark mode, shadows, and borders)
- **Header:** `.calculator-sticky-header` (Keeps results visible on mobile)
- **Result Text:** `.calculator-main-display h1` (Big text, auto-adapts color)
- **Section Headers:** `.calculator-section-head` (Plain text, no numbering. E.g., "Assumptions" not "1. Assumptions")
- **Input Groups:** `.calculator-field` (Handles labels, inputs, focus states). **Every `<label>` must have a `for` attribute matching the input's `id`**
- **Badges:** `.upside-badge` (Green/Red text for secondary stats)

#### Color Variables (REQUIRED - No Hardcoded Colors)

Always use the site's color variables defined in `assets/scss/style.scss`:

- **Light Mode:** `$light-background`, `$light-text`, `$light-icon`
- **Dark Mode:** `$dark-background`, `$dark-text`, `$dark-icon`
- **Buttons:** `$button-color-dark`, `$button-color-light`

**Never use hardcoded colors like `#ef4444`, `#ffffff`, `#000000`, etc.** Always include `@media (prefers-color-scheme: dark)` media queries to support both light and dark themes.

Example:

```scss
.my-component {
  background-color: $light-background;
  color: $light-text;
  border-color: $light-icon;

  @media (prefers-color-scheme: dark) {
    background-color: $dark-background;
    color: $dark-text;
    border-color: $dark-icon;
  }
}
```

#### Mode Selection Pattern

When a calculator offers multiple modes or models, use a dropdown `<select>` element rather than radio buttons. Dropdowns integrate seamlessly with the calculator UI and save space.

**✓ Correct:**

```html
<div class="calculator-field">
  <label for="inputMode">Input Mode</label>
  <select id="inputMode">
    <option value="manual" selected>Manual Input</option>
    <option value="search">Ticker Search (API)</option>
  </select>
</div>
```

**✗ Avoid:** Radio buttons take up unnecessary horizontal space and break the visual consistency of the calculator layout.

In JavaScript, retrieve the dropdown value with:

```javascript
const mode = document.getElementById("inputMode").value;

// Listen for changes
document
  .getElementById("inputMode")
  .addEventListener("change", handleModeChange);
```

### 4. Common Pitfalls to Avoid

1.  **Duplicate IDs:** Ensure all input IDs are unique within the page.
2.  **Hardcoded Colors:** Never use `color: black` or `white` in inline styles. Use the standard classes so Dark Mode works automatically.
3.  **Missing `shareable.js`:** If you forget to include the shareable script in the HTML, URL params won't work.
4.  **Inline Event Handlers:** Avoid `oninput="..."` attributes in HTML. Use `addEventListener()` in your JavaScript instead (required for CSP compliance).
5.  **Inline JS:** Avoid `<script>` tags inside the HTML. Keep logic in `assets/js/`.
6.  **Inline Styles:** Avoid inline styles in the HTML. Use the standard classes for styling or add classes via `assets/scss/tools/_calculator.scss`.

---

## Standard Operating Procedure for Chart Tools

Chart tools are reusable, interactive line charts with optional quartile bands. These tools use HTMX for interactivity and Chart.js for rendering. The `LineChart` templ component outputs data attributes that are consumed by an external JavaScript file—this approach ensures CSP compliance without inline scripts.

### CSP Compliance

✅ **No inline event handlers** – Use `hx-trigger` attributes instead of `onclick`  
✅ **No inline styles** – Use CSS classes from `_chart-tools.scss`  
✅ **No inline scripts** – Chart initialization via external `assets/js/chart-init.js`  
✅ **Data-driven rendering** – Chart.js setup passed via `data-chart` attributes

### 1. File Structure

Each chart tool requires four files:

1.  **Content:** `content/tools/[tool-name].md` (Defines metadata & URL)
2.  **Layout:** `layouts/tools/[tool-name].html` (HTMX-powered HTML structure—copy from msindex)
3.  **Handler:** `internal/handlers/[tool-name].go` (Data fetching and calculation logic)
4.  **Templ:** `internal/templates/linechart.templ` (single-series `LineChart`) or `internal/templates/multichart.templ` (multi-series `MultiLineChart`) — shared across chart tools

#### Shared Packages

For FRED-based chart tools, two reusable internal packages are available:

- **`internal/fred`** – FRED API client for fetching economic data series
  - `FetchSeries(seriesID, opts)` – Fetches observations with configurable options
  - `FetchOptions` struct – Configure observation_start, observation_end, frequency, units, etc.
- **`internal/charts`** – Shared chart utilities
  - `CalculateRangeStart(rangeParam)` – Converts UI range params ("1y", "5y", "max", etc.) to date filters

Additional sources:

- **`internal/yahoo`** – Stateless client for the public Yahoo Finance chart API. `New(opts...)` with `WithBaseURL`/`WithHTTPClient`; `FetchMonthly(symbol)` returns `[]PricePoint`. Used as the live gold-price tail (GC=F) and for live price series generally. Covered by httptest-based unit tests.
- **`internal/cfs`** – Client for the Center for Financial Stability Divisia workbook. CFS ships only XLSX, so `FetchM4Index()` downloads and parses the file at runtime (zip + XML). Covered by httptest-based unit tests.
- **`internal/wb`** – Client for the World Bank indicator API. `FetchIndicator(country, indicator)` returns annual `[]Point`, e.g. general government expense as a share of GDP (`GC.XPN.TOTL.GD.ZS`). Covered by httptest-based unit tests.
- **`internal/data`** – `go:embed` data assets (e.g. `GoldPriceCSV`, World Bank Pink Sheet gold, 1960-2024). Series that end before today are extended at runtime by callers from a live source scaled to the embedded level. `.air.toml` watches `csv` so edits rebuild.

The generic `LineChart` templ component (in `internal/templates/linechart.templ`) outputs chart config as `data-chart` attributes. Multi-series tools use `MultiLineChart` and `MultiChartDownloads` from `internal/templates/multichart.templ`. The external `assets/js/chart-init.js` file handles all initialization and reinitializes on HTMX swaps.

---

### 2. Step-by-Step Implementation Guide

#### Step 1: Create the Content File

**File:** `content/tools/[tool-name].md`

**Important:** Setting `tool_type: "chart"` automatically loads Chart.js and the zoom plugin in baseof.html. Do NOT include these scripts in your layout.

```markdown
---
title: "Tool Name"
description: "A short description of what this metric represents."
layout: "[tool-name]"
tool_type: "chart"
---

#### About [Tool Name]

Detailed explanation of the metric, calculation method, and data sources.

**Data Source:** U.S. Federal Reserve Economic Data (FRED)

- Series 1: SERIES_ID_1
- Series 2: SERIES_ID_2
- Frequency: Quarterly
```

#### Step 2: Create the Handler

**File:** `internal/handlers/[tool-name].go`

The handler must:

1. Parse `range` query param (default: "max", options: "1y", "5y", "10y", "20y", "50y")
2. Parse overlay query param using `r.URL.Query().Get("quartiles") == "on"` (or `"average"`). Returns true when param is `"on"`, false for `"off"` or absent.
3. Use `internal/charts.CalculateRangeStart(rangeParam)` to get start date
4. Use `internal/fred.FetchSeries(seriesID, opts)` to fetch FRED data
5. Convert to `LineChartData` format
6. Cache results using `internal/cache` for 24 hours
7. Call `templates.LineChart()`

```go
package handlers

import (
	"bytes"
	"net/http"
	"github.com/shanehull/shanehull.com/internal/templates"
)

func MyChartHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// 1. Parse query parameters
	rangeParam := r.URL.Query().Get("range")
	if rangeParam == "" {
		rangeParam = "max"
	}
	showQuartiles := r.URL.Query().Get("quartiles") == "on"

	// 2. Fetch data (implement your data fetching logic)
	data := fetchMyData(rangeParam, showQuartiles)

	// 3. Convert to LineChartData
	chartData := make([]templates.LineChartData, len(data))
	for i, d := range data {
		chartData[i] = templates.LineChartData{
			Date:      d.DateString,
			Value:     d.MetricValue,
			Quartile1: d.Q1,
			Quartile3: d.Q3,
		}
	}

	// 4. Render using generic LineChart template
	options := map[string]string{
		"mainLabel":    "Tool Display Name",
		"yAxisLabel":   "Metric Unit",
		"showQuartiles": "false",
		"showAverage":  "false",
	}
	if showQuartiles {
		options["showQuartiles"] = "true"
	}
	// Set showAverage to "true" if your tool wants to display the average line
	component := templates.LineChart("chart-canvas", chartData, showQuartiles, options)

	buf := new(bytes.Buffer)
	defer buf.Reset()

	if err := component.Render(r.Context(), buf); err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(buf.Bytes())
}

// Implement your data fetching and calculation logic here
func fetchMyData(rangeParam string, showQuartiles bool) []MyData {
	// TODO: Fetch from FRED API or database
	// TODO: If showQuartiles is true, calculate Q1 and Q3
	return []MyData{}
}
```

#### Caching Chart Data

For better performance, cache chart calculations using the `internal/cache` package. Example pattern for your handler:

```go
package handlers

import (
	"github.com/shanehull/shanehull.com/internal/cache"
	"github.com/shanehull/shanehull.com/internal/templates"
	"time"
)

const cacheTTL = 24 * time.Hour

var chartCache = cache.New()

func MyChartHandler(w http.ResponseWriter, r *http.Request) {
	rangeParam := r.URL.Query().Get("range")
	if rangeParam == "" {
		rangeParam = "max"
	}
	showQuartiles := r.URL.Query().Get("quartiles") == "on"

	// Generate cache key
	cacheKey := fmt.Sprintf("mychart:%s:%v", rangeParam, showQuartiles)

	// Check cache first
	if cached, found := chartCache.Get(cacheKey); found {
		chartData := cached.([]templates.LineChartData)
		// Render and return cached data
		renderChart(w, r, chartData, showQuartiles)
		return
	}

	// Fetch and calculate data
	data := fetchMyData(rangeParam)
	chartData := convertToLineChartData(data, showQuartiles)

	// Cache the result for 24 hours
	chartCache.Set(cacheKey, chartData, cacheTTL)

	// Render and return
	renderChart(w, r, chartData, showQuartiles)
}
```

**Cache key format:** `toolname:rangeParam:showQuartiles`
**TTL:** 24 hours (configurable via constant)
**Note:** Each unique combination of range and quartiles settings gets its own cache entry.

#### Step 3: Create the Layout

**File:** `layouts/tools/[tool-name].html`

Copy this template exactly from `layouts/tools/msindex.html`. The layout is entirely generic and requires zero modifications.

**⚠️ Important:** Do NOT include a separate htmx script tag—htmx is already loaded globally on every page via the site's base template. Including it twice causes conflicts.

**⚠️ Important:** Chart.js and the internal init script are automatically loaded in `baseof.html` for any page with `tool_type: "chart"`. Do NOT manually load these scripts in individual tool layouts.

```html
{{ define "main" }}
<main class="container">
  <h1>{{ .Title }}</h1>
  <p class="description"><i>{{ .Description }}</i></p>
  <hr />
  <br />

  <div class="tool-instructions">{{ .Content }}</div>

  <div class="chart-tool-wrapper">
    <div class="chart-controls">
      <div class="control-group">
        <label>Time Range:</label>
        <div class="button-group">
          <label class="radio-label">
            <input
              type="radio"
              name="range"
              value="max"
              checked
              hx-get="/[tool-name]/chart"
              hx-target="#chart-inner"
              hx-include="[name=quartiles]"
              hx-swap="innerHTML"
              hx-trigger="load delay:200ms, change"
            />
            Max
          </label>
          <label class="radio-label">
            <input
              type="radio"
              name="range"
              value="10y"
              hx-get="/[tool-name]/chart"
              hx-target="#chart-inner"
              hx-include="[name=quartiles]"
              hx-swap="innerHTML"
              hx-trigger="change"
            />
            10 Year
          </label>
          <label class="radio-label">
            <input
              type="radio"
              name="range"
              value="5y"
              hx-get="/[tool-name]/chart"
              hx-target="#chart-inner"
              hx-include="[name=quartiles]"
              hx-swap="innerHTML"
              hx-trigger="change"
            />
            5 Year
          </label>
          <label class="radio-label">
            <input
              type="radio"
              name="range"
              value="1y"
              hx-get="/[tool-name]/chart"
              hx-target="#chart-inner"
              hx-include="[name=quartiles]"
              hx-swap="innerHTML"
              hx-trigger="change"
            />
            1 Year
          </label>
        </div>
      </div>

      <div class="control-group">
        <label class="checkbox-label">
          <input
            type="checkbox"
            name="quartiles"
            checked
            hx-get="/[tool-name]/chart"
            hx-target="#chart-inner"
            hx-include="[name=range]"
            hx-swap="innerHTML"
            hx-trigger="change"
          />
          Show Quartiles
        </label>
      </div>
    </div>

    <div class="chart-container">
      <canvas id="chart-canvas"></canvas>
      <div id="chart-inner"></div>
    </div>

    <div
      id="chart-downloads"
      hx-get="/[tool-name]/downloads"
      hx-include="[name=range],[name=quartiles]"
      hx-trigger="load, change from:[name=range], change from:[name=quartiles]"
      hx-swap="innerHTML"
    ></div>
  </div>

  <br />
  <hr />
  <br />
  <div class="center-items">
    <a href="/tools/" class="unchanging-link back-link"><- back to tools</a>
  </div>
</main>

{{ end }}
```

**Mode controls:** When a tool switches between measures, use a `<select name="...">` inside `.chart-controls` instead of extra radio groups. Add the select to every `hx-include` that carries state and to the download trigger. `chart-shareable.js` restores selects alongside radios and checkboxes from the query string. Styling comes from `.chart-controls select`.

#### Step 4: Create Download Handlers

You need three handlers: one for the chart rendering, one for generating download links, and two for returning data (JSON and CSV).

**Downloads Handler** (generates HTMX-swapped links):

```go
func MyChartDownloadsHandler(w http.ResponseWriter, r *http.Request) {
	rangeParam := r.URL.Query().Get("range")
	if rangeParam == "" {
		rangeParam = "max"
	}
	showQuartiles := r.URL.Query().Get("quartiles") == "on"

	// Use the reusable templ component - just pass your tool name
	component := templates.ChartDownloads("[tool-name]", rangeParam, map[string]string{
		"quartiles": templates.Param(showQuartiles),
	})

	buf := new(bytes.Buffer)
	defer buf.Reset()

	if err := component.Render(r.Context(), buf); err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(buf.Bytes())
}
```

**Data Handlers** (JSON and CSV) follow the same pattern as the chart handler—fetch data, accept `range` and `quartiles` params, and return files with proper headers.

#### Step 5: Register the Handlers

**File:** `cmd/server/main.go`

Add all handlers to the mux:

```go
mux.HandleFunc(
	"/[tool-name]/chart",
	middleware.CORS(
		http.HandlerFunc(
			handlers.[ToolName]Handler,
		),
		allowedOrigin,
	),
)

mux.HandleFunc(
	"/[tool-name]/downloads",
	middleware.CORS(
		http.HandlerFunc(
			handlers.[ToolName]DownloadsHandler,
		),
		allowedOrigin,
	),
)

mux.HandleFunc(
	"/[tool-name]/data",
	middleware.CORS(
		http.HandlerFunc(
			handlers.[ToolName]DataHandler,
		),
		allowedOrigin,
	),
)

mux.HandleFunc(
	"/[tool-name]/data.csv",
	middleware.CORS(
		http.HandlerFunc(
			handlers.[ToolName]CSVHandler,
		),
		allowedOrigin,
	),
)
```

---

### 3. Chart Overlay Options

The `LineChart` template supports optional overlays via the `options` map:

- **`showQuartiles`**: Set to `"true"` to display Q1 (25th percentile) and Q3 (75th percentile) lines. Defaults to `"false"`. Only shows if quartile data is provided.
- **`showAverage`**: Set to `"true"` to display a horizontal average line. Defaults to `"false"`. Only shows if average data is provided.
- **`showSecondary`**: Set to `"true"` to draw the `Secondary` series as a dashed amber line. Defaults to `"false"`. Rows with a nil `Secondary` leave a gap. `secondaryLabel` sets the legend label; it defaults to `"Secondary"`.
- **`showHighlight`**: Set to `"true"` to colour and enlarge points where `Highlight` is true. Defaults to `"false"`.
- **`shades`**: JSON array of `{"from", "to", "label"}` bands drawn behind the data. Each `from` and `to` must match a label in the series; bands outside the selected range are skipped.

Example:

```go
options := map[string]string{
	"mainLabel":      "My Chart",
	"yAxisLabel":     "Values",
	"showQuartiles":  "true", // Show quartile bands
	"showAverage":    "true", // Show average line
	"showSecondary":  "true", // Show the secondary series
	"showHighlight":  "true", // Mark highlighted points
	"secondaryLabel": "Local threshold",
}
```

All overlays are optional and can be independently controlled per chart.

---

### 4. LineChartData Format

All chart tools use this generic data structure:

```go
type LineChartData struct {
	Date      string   `json:"date"`                // ISO date: "2024-01-01"
	Value     float64  `json:"value"`               // Main metric value
	Quartile1 float64  `json:"quartile1,omitempty"` // Q1 (25th percentile)
	Quartile3 float64  `json:"quartile3,omitempty"` // Q3 (75th percentile)
	Average   float64  `json:"average,omitempty"`   // Average line
	Secondary *float64 `json:"secondary,omitempty"` // Comparison series, nil leaves a gap
	Highlight bool     `json:"highlight,omitempty"` // Emphasised point
	Gap       bool     `json:"-"`                   // Emits null in the value array
}
```

Use `omitempty` to exclude fields from JSON when they're zero-valued. Only set fields that your tool needs.

`Secondary` is a pointer so a missing secondary emits `null` rather than zero. `Highlight` marks a point for emphasis; the chart draws it amber and larger. `Gap` emits `null` for the value so the line breaks instead of connecting across a missing observation. Leave `Gap` false for every other tool.

---

### 5. How the LineChart Templ Works

The `LineChart` templ function outputs a `<div>` element with a `data-chart` attribute containing JSON-serialized chart configuration. This is consumed by `assets/js/chart-init.js`.

**Key Points:**

- The templ does NOT output inline `<script>` tags
- Chart config is passed as JSON via the `data-chart` attribute
- `initChartFromData()` is called on page load and after each HTMX swap via the event listener in `chart-init.js`
- The function destroys any existing chart instance before creating a new one

Example output:

```html
<div
  data-chart='{"labels":["2024-01","2024-02"],"datasets":[...],"yAxisLabel":"Value","canvasId":"chart-canvas"}'
></div>
```

---

### 6. Key Features (Automatic)

✅ **Dark mode support** – Uses site color variables (`$light-icon`, `$dark-icon`)  
✅ **HTMX interactivity** – Controls trigger API requests, swapped content reinitializes chart  
✅ **Time range selection** – Max, 10Y, 5Y, 1Y buttons  
✅ **Optional quartile bands** – Toggle with checkbox  
✅ **Optional secondary and highlight markers**: `showSecondary` and `showHighlight`  
✅ **Optional shaded ranges**: `shades`  
✅ **Chart zoom/pan** – Drag to select time range, scroll wheel to zoom, pinch on mobile (via chartjs-plugin-zoom)  
✅ **Chart destruction/recreation** – Handles HTMX swaps correctly  
✅ **Responsive design** – Works on mobile and desktop  
✅ **CSP compliant** – No inline scripts, all JS external
✅ **URL param sharing** – Controls sync to browser URL via `chart-shareable.js`, loaded in `chart-scripts.html` partial. URLs like `/tools/msindex/?range=5y&quartiles=on` restore chart state on load. The script handles radio inputs, checkboxes and selects. Overlay params use explicit `on`/`off` values (not just presence/absence), and Go handlers check `r.URL.Query().Get("param") == "on"`.

---

### 7. Download UI in Layout

Add this section to your template to display download links that update when controls change:

```html
<div
  id="chart-downloads"
  hx-get="/[tool-name]/downloads"
  hx-include="[name=range],[name=overlayParam]"
  hx-trigger="load, change from:.chart-controls input"
  hx-swap="innerHTML"
></div>
```

The `/[tool-name]/downloads` handler uses the reusable `ChartDownloads` templ component:

```go
component := templates.ChartDownloads("[tool-name]", rangeParam, map[string]string{
	"quartiles": templates.Param(showQuartiles),
})
```

Pass every control that should carry into the download URL. `templates.Param` emits the explicit `on`/`off` value, so handlers can check `== "on"`. Keys are encoded in sorted order, so a given state always produces the same links.

### 8. Common Pitfalls to Avoid

1. **Missing FRED API key:** Store in `FRED_API_KEY` env var
2. **Wrong query param names:** Use `range` exactly (lowercase) and your custom overlay param name
3. **Forgetting `templates.LineChart` import:** Add to handler file
4. **Not destroying old chart:** Chart.js destruction handled in `assets/js/chart-init.js` via `window.lineChartInstance.destroy()`
5. **Download links intercepted by HTMX:** Add `hx-boost="false"` to download links
6. **Downloads not reflecting UI state:** Use `hx-include="[name=range],[name=overlayParam]"` to send form values
7. **Trigger syntax:** Use `change from:.chart-controls input` to listen to control changes on a parent
8. **Hardcoded endpoint URLs:** Always use relative paths like `/[tool-name]/chart`
9. **Forgetting to include chart-init.js:** The external script is required for CSP compliance and chart initialization. It listens to `htmx:afterSwap` events automatically.
10. **HTMX includes for missing controls:** If you remove a control (e.g., quartiles checkbox), remove it from `hx-include` attributes too. Orphaned form fields in HTMX will cause requests to fail silently.
11. **Overlay parameter names:** Use `ChartDownloads(toolName, rangeParam, params)` and pass a map of every control that should carry into the download URL (e.g., `{"quartiles": templates.Param(showQuartiles)}` for msindex). The template builds the links dynamically, including all params plus the current range.
12. **hx-boost navigation:** Add `hx-trigger="load delay:200ms, change"` to the default "max" radio button for the chart, and `hx-trigger="load, change from:..."` on the downloads div. These elements are always in the DOM, so `load` fires on both hard refreshes and hx-boost navigation. The 200ms delay ensures `chart-init.js` has loaded and registered the `htmx:afterSwap` listener before the trigger fires, preventing race conditions on slow mobile connections.

---

## Multi-Series Chart Tools

Use this pattern when a chart stacks two or more independent lines the user can toggle on and off (e.g. the spending-gdp tool comparing countries). Render with `MultiLineChart`; single-series tools keep `LineChart`.

### Data model

The handler builds one shared, sorted `labels` slice plus one `[]*float64` per series, aligned by index. `nil` renders as a gap in the line.

```go
type MultiLineChartSeries struct {
	Label  string
	Color  string
	Values []*float64
}

component := templates.MultiLineChart("chart-canvas", labels, series, "Debt divided by gold market value")
```

### Legend toggles

There are no per-series controls in the layout. Chart.js legends already click-to-hide each dataset, so every series is always rendered server-side and hidden or shown from the legend. The only control is the range radio group.

- Point every `hx-include` at `#chart-controls` (the range radios) so each request carries the current range.
- The handler renders the full configured series set; a line is only plotted when it carries data in its array.
- Cache key format: `toolname:rangeParam`.

### Downloads

`MultiChartDownloads(toolName, rangeParam, series)` renders JSON/CSV links carrying the current range. The data and CSV handlers return wide format: JSON objects `{"date": "...", "a": 1.2, "b": 2.0}` and one CSV column per configured series, omitting nil quarters.

### Reference implementation

`internal/handlers/spending-gdp.go`. The handler drives series from a data slice binding a code, name, source series and chart color; for spending-gdp the series are seven countries. The World Bank expense series are percent-of-GDP, so the value is plotted directly with no currency conversion. `internal/yahoo` covers the live-price leg for tools that need one.

---

## Rendering Math (KaTeX)

To typeset LaTeX on a page, set `math: true` in the content frontmatter. `baseof.html` then includes `layouts/partials/latex.html`, which loads KaTeX (CSS, core, auto-render) with SRI hashes plus the site's `assets/js/katex-init.js` bootstrap.

- Write math in markdown as `$$...$$`. goldmark has no math extension, so delimiters pass through as text for auto-render.
- `katex-init.js` calls `renderMathInElement` on `DOMContentLoaded` and after every `htmx:afterSwap`, so math survives hx-boost navigation. Delimiters are configured there. No inline scripts (CSP compliant).
- Upgrading KaTeX means updating the SRI hashes in the partial AND the KaTeX origins in `internal/middleware/csp.go` (`script-src`).

---

## Updating Dependencies

**CDN JS libs** (htmx, chart.js, chartjs-plugin-zoom, KaTeX): update version + SRI hash in the canonical partial (`layouts/partials/chart-js.html` for chart.js, `layouts/partials/chart-scripts.html` for the chart plugin bundle, `layouts/partials/latex.html` for KaTeX CSS/core/auto-render) AND the CSP header (`internal/middleware/csp.go`). All chart.js consumers must use `{{ partial "chart-js.html" . }}` — never inline the CDN URL. Compute `sha384` hash: `curl -sL "<url>" | openssl dgst -sha384 -binary | openssl base64 -A`.

**Embedded data assets** (`internal/data/*.csv`): snapshots embedded at build time. Refresh any series that is not self-updating: re-download the source (e.g. the Center for Financial Stability Divisia M4 workbook), regenerate the CSV into `internal/data/`, and rebuild. `.air.toml` watches `csv`, so edits trigger a rebuild automatically. Sources that publish only as XLS with no API (CFS Divisia M4) are embedded for this reason; series with a live end (gold price) are extended at runtime from a live source scaled to the embedded level.

**Go modules:** `go get <module>@<version> && go mod tidy`.

**GitHub Actions:** bump version tags in `.github/workflows/*.yaml`. Check latest tag: `curl -sL https://api.github.com/repos/<owner>/<repo>/releases/latest | python3 -c "import sys,json; print(json.load(sys.stdin)['tag_name'])"`.
