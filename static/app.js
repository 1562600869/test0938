const API_BASE = '/api';

let batches = [];
let sales = [];

document.addEventListener('DOMContentLoaded', function() {
    initTabs();
    initModals();
    loadBatches();
    loadSales();
    loadInventory();
    loadProfit();
    loadPriceTrend();
});

function initTabs() {
    const navBtns = document.querySelectorAll('.nav-btn');
    const tabContents = document.querySelectorAll('.tab-content');

    navBtns.forEach(btn => {
        btn.addEventListener('click', () => {
            const tabId = btn.dataset.tab;
            navBtns.forEach(b => b.classList.remove('active'));
            tabContents.forEach(tc => tc.classList.remove('active'));
            btn.classList.add('active');
            document.getElementById(tabId).classList.add('active');

            if (tabId === 'inventory') loadInventory();
            if (tabId === 'profit') loadProfit();
            if (tabId === 'trend') loadPriceTrend();
        });
    });
}

function initModals() {
    const batchModal = document.getElementById('batchModal');
    const saleModal = document.getElementById('saleModal');
    const closeBtns = document.querySelectorAll('.close');
    const cancelBtns = document.querySelectorAll('.btn-cancel');

    document.getElementById('addBatchBtn').addEventListener('click', () => openBatchModal());
    document.getElementById('addSaleBtn').addEventListener('click', () => openSaleModal());

    closeBtns.forEach(btn => {
        btn.addEventListener('click', () => {
            batchModal.classList.remove('show');
            saleModal.classList.remove('show');
        });
    });

    cancelBtns.forEach(btn => {
        btn.addEventListener('click', () => {
            batchModal.classList.remove('show');
            saleModal.classList.remove('show');
        });
    });

    window.addEventListener('click', (e) => {
        if (e.target === batchModal) batchModal.classList.remove('show');
        if (e.target === saleModal) saleModal.classList.remove('show');
    });

    document.getElementById('batchPrice').addEventListener('input', updateBatchPriceYuan);
    document.getElementById('salePrice').addEventListener('input', updateSalePriceYuan);
    document.getElementById('saleQuantity').addEventListener('input', updateSalePriceYuan);
    document.getElementById('saleBatchId').addEventListener('change', updateBatchRemaining);

    document.getElementById('batchForm').addEventListener('submit', handleBatchSubmit);
    document.getElementById('saleForm').addEventListener('submit', handleSaleSubmit);
}

function updateBatchPriceYuan() {
    const price = parseInt(document.getElementById('batchPrice').value) || 0;
    document.getElementById('batchPriceYuan').textContent = (price / 100).toFixed(2);
}

function updateSalePriceYuan() {
    const price = parseInt(document.getElementById('salePrice').value) || 0;
    const qty = parseFloat(document.getElementById('saleQuantity').value) || 0;
    document.getElementById('salePriceYuan').textContent = (price / 100).toFixed(2);
    document.getElementById('saleAmount').textContent = ((price * qty) / 100).toFixed(2);
}

async function updateBatchRemaining() {
    const batchId = document.getElementById('saleBatchId').value;
    if (!batchId) {
        document.getElementById('batchRemaining').textContent = '0';
        return;
    }

    try {
        const res = await fetch(`${API_BASE}/inventory`);
        const inventory = await res.json();
        const item = inventory.find(i => i.batchId === parseInt(batchId));
        document.getElementById('batchRemaining').textContent = item ? item.remaining.toFixed(2) : '0';
    } catch (e) {
        document.getElementById('batchRemaining').textContent = '0';
    }
}

function openBatchModal(batch = null) {
    const modal = document.getElementById('batchModal');
    const title = document.getElementById('batchModalTitle');
    const form = document.getElementById('batchForm');

    form.reset();
    document.getElementById('batchId').value = '';
    document.getElementById('batchPriceYuan').textContent = '0';

    if (batch) {
        title.textContent = '编辑批次';
        document.getElementById('batchId').value = batch.id;
        document.getElementById('batchOrigin').value = batch.origin;
        document.getElementById('batchSpec').value = batch.specification;
        document.getElementById('batchQuality').value = batch.quality;
        document.getElementById('batchDate').value = batch.purchaseDate;
        document.getElementById('batchQuantity').value = batch.quantity;
        document.getElementById('batchPrice').value = batch.purchasePrice;
        updateBatchPriceYuan();
    } else {
        title.textContent = '新增批次';
        document.getElementById('batchDate').value = new Date().toISOString().split('T')[0];
    }

    modal.classList.add('show');
}

function openSaleModal(sale = null) {
    const modal = document.getElementById('saleModal');
    const title = document.getElementById('saleModalTitle');
    const form = document.getElementById('saleForm');
    const batchSelect = document.getElementById('saleBatchId');

    form.reset();
    document.getElementById('saleId').value = '';
    document.getElementById('salePriceYuan').textContent = '0';
    document.getElementById('saleAmount').textContent = '0';
    document.getElementById('batchRemaining').textContent = '0';

    batchSelect.innerHTML = '<option value="">请选择批次</option>';
    batches.forEach(b => {
        const option = document.createElement('option');
        option.value = b.id;
        option.textContent = `#${b.id} ${b.origin} ${b.specification} ${b.quality}`;
        batchSelect.appendChild(option);
    });

    if (sale) {
        title.textContent = '编辑出售';
        document.getElementById('saleId').value = sale.id;
        document.getElementById('saleBatchId').value = sale.batchId;
        document.getElementById('saleDate').value = sale.saleDate;
        document.getElementById('saleQuantity').value = sale.quantity;
        document.getElementById('salePrice').value = sale.salePrice;
        updateSalePriceYuan();
        updateBatchRemaining();
    } else {
        title.textContent = '新增出售';
        document.getElementById('saleDate').value = new Date().toISOString().split('T')[0];
    }

    modal.classList.add('show');
}

async function handleBatchSubmit(e) {
    e.preventDefault();

    const batch = {
        origin: document.getElementById('batchOrigin').value,
        specification: document.getElementById('batchSpec').value,
        quality: document.getElementById('batchQuality').value,
        purchaseDate: document.getElementById('batchDate').value,
        quantity: parseFloat(document.getElementById('batchQuantity').value),
        purchasePrice: parseInt(document.getElementById('batchPrice').value)
    };

    const id = document.getElementById('batchId').value;
    const url = id ? `${API_BASE}/batches/${id}` : `${API_BASE}/batches`;
    const method = id ? 'PUT' : 'POST';

    try {
        const res = await fetch(url, {
            method,
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(batch)
        });

        if (!res.ok) throw new Error(await res.text());

        toast(id ? '批次更新成功' : '批次添加成功', 'success');
        document.getElementById('batchModal').classList.remove('show');
        loadBatches();
    } catch (err) {
        toast(err.message, 'error');
    }
}

async function handleSaleSubmit(e) {
    e.preventDefault();

    const sale = {
        batchId: parseInt(document.getElementById('saleBatchId').value),
        saleDate: document.getElementById('saleDate').value,
        quantity: parseFloat(document.getElementById('saleQuantity').value),
        salePrice: parseInt(document.getElementById('salePrice').value)
    };

    const id = document.getElementById('saleId').value;
    const url = id ? `${API_BASE}/sales/${id}` : `${API_BASE}/sales`;
    const method = id ? 'PUT' : 'POST';

    try {
        const res = await fetch(url, {
            method,
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(sale)
        });

        if (!res.ok) throw new Error(await res.text());

        toast(id ? '出售记录更新成功' : '出售记录添加成功', 'success');
        document.getElementById('saleModal').classList.remove('show');
        loadSales();
    } catch (err) {
        toast(err.message, 'error');
    }
}

async function loadBatches() {
    try {
        const res = await fetch(`${API_BASE}/batches`);
        batches = await res.json();
        renderBatches();
    } catch (err) {
        toast('加载批次失败', 'error');
    }
}

function renderBatches() {
    const tbody = document.querySelector('#batchesTable tbody');

    if (batches.length === 0) {
        tbody.innerHTML = `<tr><td colspan="9"><div class="empty-state"><p>暂无批次记录，点击右上角添加</p></div></td></tr>`;
        return;
    }

    tbody.innerHTML = batches.map(b => `
        <tr>
            <td>${b.id}</td>
            <td>${b.origin}</td>
            <td>${b.specification}</td>
            <td>${b.quality}</td>
            <td>${b.purchaseDate}</td>
            <td>${b.quantity.toFixed(2)}</td>
            <td>${b.purchasePrice}</td>
            <td>¥${(b.purchasePrice / 100).toFixed(2)}</td>
            <td>
                <button class="btn btn-sm btn-edit" onclick='editBatch(${JSON.stringify(b)})'>编辑</button>
                <button class="btn btn-sm btn-delete" onclick="deleteBatch(${b.id})">删除</button>
            </td>
        </tr>
    `).join('');
}

function editBatch(batch) {
    openBatchModal(batch);
}

async function deleteBatch(id) {
    if (!confirm('确定要删除这个批次吗？相关的出售记录也会被删除。')) return;

    try {
        const res = await fetch(`${API_BASE}/batches/${id}`, { method: 'DELETE' });
        if (!res.ok) throw new Error(await res.text());
        toast('批次删除成功', 'success');
        loadBatches();
        loadSales();
    } catch (err) {
        toast(err.message, 'error');
    }
}

async function loadSales() {
    try {
        const res = await fetch(`${API_BASE}/sales`);
        sales = await res.json();
        renderSales();
    } catch (err) {
        toast('加载出售记录失败', 'error');
    }
}

function renderSales() {
    const tbody = document.querySelector('#salesTable tbody');

    if (sales.length === 0) {
        tbody.innerHTML = `<tr><td colspan="8"><div class="empty-state"><p>暂无出售记录，点击右上角添加</p></div></td></tr>`;
        return;
    }

    tbody.innerHTML = sales.map(s => `
        <tr>
            <td>${s.id}</td>
            <td>#${s.batchId} ${s.batchOrigin} ${s.batchSpec} ${s.batchQuality}</td>
            <td>${s.saleDate}</td>
            <td>${s.quantity.toFixed(2)}</td>
            <td>${s.salePrice}</td>
            <td>¥${(s.salePrice / 100).toFixed(2)}</td>
            <td>¥${((s.salePrice * s.quantity) / 100).toFixed(2)}</td>
            <td>
                <button class="btn btn-sm btn-edit" onclick='editSale(${JSON.stringify(s)})'>编辑</button>
                <button class="btn btn-sm btn-delete" onclick="deleteSale(${s.id})">删除</button>
            </td>
        </tr>
    `).join('');
}

function editSale(sale) {
    openSaleModal(sale);
}

async function deleteSale(id) {
    if (!confirm('确定要删除这条出售记录吗？')) return;

    try {
        const res = await fetch(`${API_BASE}/sales/${id}`, { method: 'DELETE' });
        if (!res.ok) throw new Error(await res.text());
        toast('出售记录删除成功', 'success');
        loadSales();
    } catch (err) {
        toast(err.message, 'error');
    }
}

async function loadInventory() {
    try {
        const res = await fetch(`${API_BASE}/inventory`);
        const inventory = await res.json();
        renderInventory(inventory);
    } catch (err) {
        toast('加载库存失败', 'error');
    }
}

function renderInventory(inventory) {
    const tbody = document.querySelector('#inventoryTable tbody');

    if (inventory.length === 0) {
        tbody.innerHTML = `<tr><td colspan="8"><div class="empty-state"><p>暂无库存</p></div></td></tr>`;
        return;
    }

    tbody.innerHTML = inventory.map(item => `
        <tr>
            <td>${item.batchId}</td>
            <td>${item.origin}</td>
            <td>${item.specification}</td>
            <td>${item.quality}</td>
            <td>${item.totalQuantity.toFixed(2)}</td>
            <td>${item.soldQuantity.toFixed(2)}</td>
            <td><strong>${item.remaining.toFixed(2)}</strong></td>
            <td>¥${(item.purchasePrice / 100).toFixed(2)}</td>
        </tr>
    `).join('');
}

async function loadProfit() {
    try {
        const res = await fetch(`${API_BASE}/profit`);
        const profits = await res.json();
        renderProfit(profits);
    } catch (err) {
        toast('加载盈亏统计失败', 'error');
    }
}

function renderProfit(profits) {
    const tbody = document.querySelector('#profitTable tbody');

    if (profits.length === 0) {
        tbody.innerHTML = `<tr><td colspan="9"><div class="empty-state"><p>暂无销售记录</p></div></td></tr>`;
        return;
    }

    tbody.innerHTML = profits.map(p => {
        const profitClass = p.profit >= 0 ? 'profit-positive' : 'profit-negative';
        const profitSign = p.profit >= 0 ? '+' : '';
        const profitRate = p.totalCost > 0 ? ((p.profit / p.totalCost) * 100).toFixed(2) : '0.00';
        const rateClass = p.profit >= 0 ? 'profit-positive' : 'profit-negative';

        return `
            <tr>
                <td>${p.batchId}</td>
                <td>${p.origin}</td>
                <td>${p.specification}</td>
                <td>${p.quality}</td>
                <td>${p.soldQuantity.toFixed(2)}</td>
                <td>¥${(p.totalCost / 100).toFixed(2)}</td>
                <td>¥${(p.totalRevenue / 100).toFixed(2)}</td>
                <td class="${profitClass}">${profitSign}¥${(p.profit / 100).toFixed(2)}</td>
                <td class="${rateClass}">${profitSign}${profitRate}%</td>
            </tr>
        `;
    }).join('');
}

async function loadPriceTrend() {
    try {
        const res = await fetch(`${API_BASE}/prices`);
        const prices = await res.json();
        renderPriceChart(prices);
        renderTrendLegend(prices);
    } catch (err) {
        toast('加载价格趋势失败', 'error');
    }
}

function renderPriceChart(prices) {
    const canvas = document.getElementById('priceChart');
    const ctx = canvas.getContext('2d');

    const rect = canvas.getBoundingClientRect();
    canvas.width = rect.width * window.devicePixelRatio;
    canvas.height = rect.height * window.devicePixelRatio;
    ctx.scale(window.devicePixelRatio, window.devicePixelRatio);

    const width = rect.width;
    const height = rect.height;
    const padding = { top: 40, right: 40, bottom: 60, left: 80 };
    const chartWidth = width - padding.left - padding.right;
    const chartHeight = height - padding.top - padding.bottom;

    ctx.clearRect(0, 0, width, height);

    if (prices.length === 0) {
        ctx.fillStyle = '#a0aec0';
        ctx.font = '16px sans-serif';
        ctx.textAlign = 'center';
        ctx.fillText('暂无价格数据', width / 2, height / 2);
        return;
    }

    const priceValues = prices.map(p => p.purchasePrice);
    const minPrice = Math.min(...priceValues);
    const maxPrice = Math.max(...priceValues);
    const pricePadding = (maxPrice - minPrice) * 0.1 || 100;
    const yMin = Math.max(0, minPrice - pricePadding);
    const yMax = maxPrice + pricePadding;

    ctx.strokeStyle = '#e2e8f0';
    ctx.lineWidth = 1;

    const yTicks = 5;
    for (let i = 0; i <= yTicks; i++) {
        const y = padding.top + (chartHeight / yTicks) * i;
        const price = yMax - ((yMax - yMin) / yTicks) * i;

        ctx.beginPath();
        ctx.moveTo(padding.left, y);
        ctx.lineTo(width - padding.right, y);
        ctx.stroke();

        ctx.fillStyle = '#718096';
        ctx.font = '12px sans-serif';
        ctx.textAlign = 'right';
        ctx.fillText(`¥${(price / 100).toFixed(2)}`, padding.left - 10, y + 4);
    }

    const xStep = prices.length > 1 ? chartWidth / (prices.length - 1) : 0;

    const gradient = ctx.createLinearGradient(0, padding.top, 0, height - padding.bottom);
    gradient.addColorStop(0, 'rgba(102, 126, 234, 0.3)');
    gradient.addColorStop(1, 'rgba(102, 126, 234, 0)');

    ctx.beginPath();
    prices.forEach((p, i) => {
        const x = padding.left + xStep * i;
        const y = padding.top + chartHeight - ((p.purchasePrice - yMin) / (yMax - yMin)) * chartHeight;

        if (i === 0) {
            ctx.moveTo(x, height - padding.bottom);
            ctx.lineTo(x, y);
        } else {
            ctx.lineTo(x, y);
        }
    });
    if (prices.length > 0) {
        ctx.lineTo(padding.left + xStep * (prices.length - 1), height - padding.bottom);
        ctx.closePath();
        ctx.fillStyle = gradient;
        ctx.fill();
    }

    ctx.beginPath();
    ctx.strokeStyle = '#667eea';
    ctx.lineWidth = 3;
    ctx.lineCap = 'round';
    ctx.lineJoin = 'round';

    prices.forEach((p, i) => {
        const x = padding.left + xStep * i;
        const y = padding.top + chartHeight - ((p.purchasePrice - yMin) / (yMax - yMin)) * chartHeight;

        if (i === 0) {
            ctx.moveTo(x, y);
        } else {
            ctx.lineTo(x, y);
        }
    });
    ctx.stroke();

    prices.forEach((p, i) => {
        const x = padding.left + xStep * i;
        const y = padding.top + chartHeight - ((p.purchasePrice - yMin) / (yMax - yMin)) * chartHeight;

        ctx.beginPath();
        ctx.arc(x, y, 6, 0, Math.PI * 2);
        ctx.fillStyle = 'white';
        ctx.fill();
        ctx.strokeStyle = '#667eea';
        ctx.lineWidth = 3;
        ctx.stroke();

        ctx.fillStyle = '#2d3748';
        ctx.font = 'bold 12px sans-serif';
        ctx.textAlign = 'center';
        ctx.fillText(`¥${(p.purchasePrice / 100).toFixed(2)}`, x, y - 15);

        ctx.fillStyle = '#718096';
        ctx.font = '11px sans-serif';
        ctx.save();
        ctx.translate(x, height - padding.bottom + 20);
        ctx.rotate(-Math.PI / 4);
        ctx.fillText(p.purchaseDate, 0, 0);
        ctx.restore();
    });

    ctx.fillStyle = '#4a5568';
    ctx.font = '14px sans-serif';
    ctx.textAlign = 'center';
    ctx.fillText('购入日期', width / 2, height - 10);

    ctx.save();
    ctx.translate(20, height / 2);
    ctx.rotate(-Math.PI / 2);
    ctx.fillText('购入单价 (元/克)', 0, 0);
    ctx.restore();
}

function renderTrendLegend(prices) {
    const legend = document.getElementById('trendLegend');

    if (prices.length === 0) {
        legend.innerHTML = '';
        return;
    }

    legend.innerHTML = prices.map(p => `
        <div class="legend-item">
            <span class="legend-dot"></span>
            <span>${p.purchaseDate}: ¥${(p.purchasePrice / 100).toFixed(2)}/克 (${p.purchasePrice}分/克)</span>
        </div>
    `).join('');
}

function toast(message, type = 'success') {
    const toast = document.createElement('div');
    toast.className = `toast ${type}`;
    toast.textContent = message;
    document.body.appendChild(toast);

    setTimeout(() => {
        toast.style.opacity = '0';
        toast.style.transform = 'translateX(100%)';
        toast.style.transition = 'all 0.3s ease';
        setTimeout(() => toast.remove(), 300);
    }, 2500);
}

window.addEventListener('resize', () => {
    if (document.getElementById('trend').classList.contains('active')) {
        loadPriceTrend();
    }
});
