/**
 * Draw optional vertical bands behind the data. Each range names a start and
 * end label in the series; ranges outside the current view are skipped.
 */
const shadePlugin = {
  id: "shades",
  beforeDatasetsDraw(chart, args, opts) {
    const ranges = (opts && opts.ranges) || [];
    if (ranges.length === 0) return;
    const labels = chart.data.labels || [];
    const dark = window.matchMedia("(prefers-color-scheme: dark)").matches;
    const fallback = dark
      ? "rgba(156, 163, 175, 0.14)"
      : "rgba(120, 113, 108, 0.14)";
    const { ctx, chartArea, scales } = chart;

    ranges.forEach(function (range) {
      const from = labels.indexOf(range.from);
      const to = labels.indexOf(range.to);
      if (from < 0 || to < 0) return;
      const x1 = scales.x.getPixelForValue(from);
      const x2 = scales.x.getPixelForValue(to);
      ctx.save();
      ctx.fillStyle = range.color || fallback;
      ctx.fillRect(
        Math.min(x1, x2),
        chartArea.top,
        Math.abs(x2 - x1),
        chartArea.bottom - chartArea.top,
      );
      if (range.label) {
        ctx.fillStyle = dark ? "#9ca3af" : "#6b7280";
        ctx.font = (chart.width < 500 ? "9px" : "11px") + " sans-serif";
        ctx.textAlign = "left";
        ctx.textBaseline = "top";
        ctx.fillText(range.label, Math.min(x1, x2) + 3, chartArea.top + 4);
      }
      ctx.restore();
    });
  },
};

/**
 * Initialize a Chart.js line chart with zoom and pan support
 */
function initChartFromData() {
  const chartElement = document.querySelector("[data-chart]");
  if (!chartElement) return;

  try {
    const config = JSON.parse(chartElement.dataset.chart);
    const canvasId = config.canvasId;

    // Destroy existing chart
    if (window.lineChartInstance) {
      window.lineChartInstance.destroy();
    }

    const ctx = document.getElementById(canvasId).getContext("2d");
    const isMobile = window.innerWidth < 768;
    const legendFontSize = isMobile ? 8 : 12;
    const tickFontSize = isMobile ? 8 : 11;
    const titleFontSize = isMobile ? 9 : 12;

    window.lineChartInstance = new Chart(ctx, {
      type: "line",
      data: {
        labels: config.labels,
        datasets: config.datasets,
      },
      plugins: [shadePlugin],
      options: {
        responsive: true,
        maintainAspectRatio: true,
        interaction: {
          mode: "index",
          intersect: false,
        },
        plugins: {
          legend: {
            display: true,
            position: "top",
            labels: {
              font: {
                size: legendFontSize,
              },
              padding: isMobile ? 10 : 15,
            },
          },
          zoom: {
            zoom: {
              wheel: {
                enabled: true,
                speed: 0.05,
              },
              pinch: {
                enabled: true,
              },
              mode: "x",
              drag: {
                enabled: true,
                backgroundColor: "rgba(225,225,225,0.3)",
              },
            },
            pan: {
              enabled: false,
            },
          },
          shades: {
            ranges: config.shades || [],
          },
        },
        scales: {
          x: {
            ticks: {
              font: {
                size: tickFontSize,
              },
            },
          },
          y: {
            type: config.yAxisType || "linear",
            ticks: {
              font: {
                size: tickFontSize,
              },
            },
            title: {
              display: true,
              text: config.yAxisLabel,
              font: {
                size: titleFontSize,
                weight: "bold",
              },
            },
          },
        },
      },
    });
  } catch (e) {
    console.error("Failed to initialize chart:", e);
  }
}

// Initialize on page load
document.addEventListener("DOMContentLoaded", initChartFromData);

// Reinitialize chart when HTMX swaps content
document.body.addEventListener("htmx:afterSwap", function (event) {
  if (event.detail.target.id === "chart-inner") {
    initChartFromData();
  }
});
