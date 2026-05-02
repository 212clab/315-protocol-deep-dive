const COLORS = {
    'TCP':      { bg: 'rgba(63, 185, 80, 0.7)',  border: '#3fb950' },
    'UDP':      { bg: 'rgba(210, 153, 34, 0.7)', border: '#d29922' },
    'HTTP/1.1': { bg: 'rgba(88, 166, 255, 0.7)', border: '#58a6ff' },
    'HTTP/2':   { bg: 'rgba(188, 140, 255, 0.7)',border: '#bc8cff' },
    'gRPC':     { bg: 'rgba(255, 123, 114, 0.7)',border: '#ff7b72' },
};

let latencyChart, percentileChart, throughputChart, setupChart;

function initCharts() {
    const defaultOpts = {
        responsive: true,
        plugins: {
            legend: { display: false },
        },
        scales: {
            y: {
                beginAtZero: true,
                grid: { color: '#21262d' },
                ticks: { color: '#8b949e' },
            },
            x: {
                grid: { color: '#21262d' },
                ticks: { color: '#8b949e' },
            }
        }
    };

    latencyChart = new Chart(document.getElementById('latencyChart'), {
        type: 'bar',
        data: { labels: [], datasets: [] },
        options: { ...defaultOpts, plugins: { ...defaultOpts.plugins, tooltip: { callbacks: { label: ctx => `${ctx.parsed.y.toFixed(3)} ms` } } } }
    });

    percentileChart = new Chart(document.getElementById('percentileChart'), {
        type: 'bar',
        data: { labels: [], datasets: [] },
        options: {
            ...defaultOpts,
            plugins: {
                legend: { display: true, labels: { color: '#8b949e' } },
            }
        }
    });

    throughputChart = new Chart(document.getElementById('throughputChart'), {
        type: 'bar',
        data: { labels: [], datasets: [] },
        options: { ...defaultOpts, plugins: { ...defaultOpts.plugins, tooltip: { callbacks: { label: ctx => `${ctx.parsed.y.toFixed(1)} MB/s` } } } }
    });

    setupChart = new Chart(document.getElementById('setupChart'), {
        type: 'bar',
        data: { labels: [], datasets: [] },
        options: { ...defaultOpts, plugins: { ...defaultOpts.plugins, tooltip: { callbacks: { label: ctx => `${ctx.parsed.y.toFixed(3)} ms` } } } }
    });
}

function updateCharts(results) {
    const labels = results.map(r => r.protocol);
    const colors = results.map(r => COLORS[r.protocol] || { bg: 'rgba(128,128,128,0.7)', border: '#888' });

    // Latency
    latencyChart.data = {
        labels,
        datasets: [{
            data: results.map(r => r.avg_latency_ns / 1e6),
            backgroundColor: colors.map(c => c.bg),
            borderColor: colors.map(c => c.border),
            borderWidth: 1,
        }]
    };
    latencyChart.update();

    // Percentiles
    percentileChart.data = {
        labels,
        datasets: [
            {
                label: 'P50',
                data: results.map(r => r.p50_latency_ns / 1e6),
                backgroundColor: colors.map(c => c.bg.replace('0.7', '0.5')),
                borderColor: colors.map(c => c.border),
                borderWidth: 1,
            },
            {
                label: 'P99',
                data: results.map(r => r.p99_latency_ns / 1e6),
                backgroundColor: colors.map(c => c.bg),
                borderColor: colors.map(c => c.border),
                borderWidth: 1,
            }
        ]
    };
    percentileChart.update();

    // Throughput
    throughputChart.data = {
        labels,
        datasets: [{
            data: results.map(r => r.throughput_mbps),
            backgroundColor: colors.map(c => c.bg),
            borderColor: colors.map(c => c.border),
            borderWidth: 1,
        }]
    };
    throughputChart.update();

    // Setup
    setupChart.data = {
        labels,
        datasets: [{
            data: results.map(r => r.conn_setup_avg_ns / 1e6),
            backgroundColor: colors.map(c => c.bg),
            borderColor: colors.map(c => c.border),
            borderWidth: 1,
        }]
    };
    setupChart.update();
}

function updateTable(results) {
    const tbody = document.getElementById('resultsBody');
    tbody.innerHTML = results.map(r => {
        const layerClass = r.layer === 'L4' ? 'layer-l4' : 'layer-l7';
        const connSetup = r.conn_setup_avg_ns > 0 ? `${(r.conn_setup_avg_ns / 1e6).toFixed(3)} ms` : 'N/A';
        return `<tr>
            <td><strong>${r.protocol}</strong></td>
            <td><span class="layer-badge ${layerClass}">${r.layer}</span></td>
            <td>${r.payload_size} B</td>
            <td>${r.iterations}</td>
            <td>${(r.avg_latency_ns / 1e6).toFixed(3)}</td>
            <td>${(r.p50_latency_ns / 1e6).toFixed(3)}</td>
            <td>${(r.p99_latency_ns / 1e6).toFixed(3)}</td>
            <td>${r.throughput_mbps.toFixed(1)} MB/s</td>
            <td>${connSetup}</td>
            <td>${r.errors}</td>
        </tr>`;
    }).join('');
}

function updateSysInfo(report) {
    if (report.system) {
        document.getElementById('sysInfo').textContent =
            `${report.system.os}/${report.system.arch} • ${report.system.num_cpu} CPUs • ${report.system.go_version}`;
    }
    if (report.timestamp) {
        document.getElementById('lastRun').textContent = new Date(report.timestamp).toLocaleString();
    }
}

async function fetchResults() {
    try {
        const resp = await fetch('/api/results');
        if (!resp.ok) return;
        const report = await resp.json();
        if (report.results && report.results.length > 0) {
            updateCharts(report.results);
            updateTable(report.results);
            updateSysInfo(report);
        }
    } catch (e) {
        console.log('No results yet:', e);
    }
}

async function runBenchmark() {
    const btn = document.getElementById('runBtn');
    const progress = document.getElementById('progress');
    const progressBar = document.getElementById('progressBar');
    const progressText = document.getElementById('progressText');

    btn.disabled = true;
    progress.classList.remove('hidden');

    const payload = document.getElementById('payloadSize').value;
    const iterations = document.getElementById('iterations').value;

    try {
        const resp = await fetch(`/api/benchmark?payload=${payload}&iterations=${iterations}`, {
            method: 'POST'
        });

        const reader = resp.body.getReader();
        const decoder = new TextDecoder();
        let buffer = '';

        while (true) {
            const { done, value } = await reader.read();
            if (done) break;

            buffer += decoder.decode(value, { stream: true });
            const lines = buffer.split('\n');
            buffer = lines.pop();

            for (const line of lines) {
                if (line.startsWith('data: ')) {
                    try {
                        const data = JSON.parse(line.slice(6));
                        if (data.type === 'progress') {
                            const pct = (data.current / data.total * 100);
                            progressBar.style.setProperty('--progress', pct + '%');
                            progressText.textContent = `${data.protocol} (${data.current}/${data.total})`;
                        } else if (data.type === 'done') {
                            updateCharts(data.report.results);
                            updateTable(data.report.results);
                            updateSysInfo(data.report);
                        }
                    } catch (e) {}
                }
            }
        }
    } catch (e) {
        console.error('Benchmark error:', e);
    }

    btn.disabled = false;
    progress.classList.add('hidden');
}

// Init
initCharts();
fetchResults();
