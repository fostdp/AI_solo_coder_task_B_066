(function (global) {
    var NS = global.CoolingPlatform = global.CoolingPlatform || {};
    var Module = {};

    var BG_COLOR = '#0a1628';
    var TEXT_COLOR = '#90a4ae';
    var GRID_COLOR = '#1e3a5f';
    var GREEN = '#00e676';
    var YELLOW = '#ffd600';
    var RED = '#ff1744';
    var CYAN = '#00bcd4';
    var ORANGE = '#ff9800';

    function setupCanvas(canvas) {
        var dpr = window.devicePixelRatio || 1;
        var rect = canvas.getBoundingClientRect();
        canvas.width = rect.width * dpr;
        canvas.height = rect.height * dpr;
        var ctx = canvas.getContext('2d');
        ctx.scale(dpr, dpr);
        return { ctx: ctx, w: rect.width, h: rect.height, dpr: dpr };
    }

    function formatTime(ts) {
        var d = new Date(ts);
        var hh = ('0' + d.getHours()).slice(-2);
        var mm = ('0' + d.getMinutes()).slice(-2);
        return hh + ':' + mm;
    }

    Module.drawCarbonChart = function (canvasId, data) {
        var canvas = document.getElementById(canvasId);
        if (!canvas || !data || !data.length) return;
        var s = setupCanvas(canvas);
        var ctx = s.ctx, w = s.w, h = s.h;
        var pad = { top: 40, right: 65, bottom: 40, left: 60 };
        var cw = w - pad.left - pad.right;
        var ch = h - pad.top - pad.bottom;

        ctx.fillStyle = BG_COLOR;
        ctx.fillRect(0, 0, w, h);

        var cumulative = data.map(function (d) { return d.cumulative_emission || 0; });
        var rates = data.map(function (d) { return d.emission_rate || 0; });
        var quota = data[0] && data[0].annual_quota ? data[0].annual_quota : null;

        var cumMin = 0;
        var cumMax = Math.max.apply(null, cumulative) * 1.1 || 100;
        var rateMax = Math.max.apply(null, rates) * 1.2 || 100;
        var cumRange = cumMax - cumMin;
        var rateRange = rateMax;

        function cumY(v) { return pad.top + ch - ((v - cumMin) / cumRange) * ch; }
        function rateY(v) { return pad.top + ch - (v / rateRange) * ch; }

        for (var v = cumMin; v <= cumMax; v += cumRange / 5) {
            var y = cumY(v);
            ctx.strokeStyle = GRID_COLOR;
            ctx.lineWidth = 0.5;
            ctx.beginPath();
            ctx.moveTo(pad.left, y);
            ctx.lineTo(pad.left + cw, y);
            ctx.stroke();
            ctx.fillStyle = TEXT_COLOR;
            ctx.font = '10px Arial';
            ctx.textAlign = 'right';
            ctx.textBaseline = 'middle';
            ctx.fillText(v.toFixed(0), pad.left - 8, y);
        }

        for (var v = 0; v <= rateMax; v += rateRange / 5) {
            var y = rateY(v);
            ctx.fillStyle = ORANGE;
            ctx.font = '10px Arial';
            ctx.textAlign = 'left';
            ctx.textBaseline = 'middle';
            ctx.fillText(v.toFixed(0), pad.left + cw + 6, y);
        }

        for (var i = 0; i < data.length; i++) {
            if (i % Math.max(1, Math.floor(data.length / 8)) === 0 || i === data.length - 1) {
                var x = pad.left + (i / (data.length - 1)) * cw;
                ctx.strokeStyle = GRID_COLOR;
                ctx.lineWidth = 0.5;
                ctx.beginPath();
                ctx.moveTo(x, pad.top);
                ctx.lineTo(x, pad.top + ch);
                ctx.stroke();
                ctx.fillStyle = TEXT_COLOR;
                ctx.font = '10px Arial';
                ctx.textAlign = 'center';
                ctx.textBaseline = 'top';
                ctx.fillText(formatTime(data[i].time), x, pad.top + ch + 6);
            }
        }

        if (quota != null) {
            var quotaY = cumY(quota);
            ctx.strokeStyle = RED;
            ctx.lineWidth = 1;
            ctx.setLineDash([6, 4]);
            ctx.beginPath();
            ctx.moveTo(pad.left, quotaY);
            ctx.lineTo(pad.left + cw, quotaY);
            ctx.stroke();
            ctx.setLineDash([]);
            ctx.fillStyle = RED;
            ctx.font = '10px Arial';
            ctx.textAlign = 'left';
            ctx.textBaseline = 'bottom';
            ctx.fillText('年度配额', pad.left + 4, quotaY - 2);
        }

        ctx.save();
        ctx.beginPath();
        ctx.rect(pad.left, pad.top, cw, ch);
        ctx.clip();

        var grad = ctx.createLinearGradient(0, pad.top, 0, pad.top + ch);
        grad.addColorStop(0, 'rgba(0,188,212,0.25)');
        grad.addColorStop(1, 'rgba(0,188,212,0)');

        ctx.beginPath();
        for (var i = 0; i < data.length; i++) {
            var x = pad.left + (i / (data.length - 1)) * cw;
            var y = cumY(cumulative[i]);
            if (i === 0) ctx.moveTo(x, y);
            else ctx.lineTo(x, y);
        }
        ctx.lineTo(pad.left + cw, pad.top + ch);
        ctx.lineTo(pad.left, pad.top + ch);
        ctx.closePath();
        ctx.fillStyle = grad;
        ctx.fill();

        ctx.strokeStyle = CYAN;
        ctx.lineWidth = 2;
        ctx.beginPath();
        for (var i = 0; i < data.length; i++) {
            var x = pad.left + (i / (data.length - 1)) * cw;
            var y = cumY(cumulative[i]);
            if (i === 0) ctx.moveTo(x, y);
            else ctx.lineTo(x, y);
        }
        ctx.stroke();

        ctx.strokeStyle = ORANGE;
        ctx.lineWidth = 1.5;
        ctx.beginPath();
        for (var i = 0; i < data.length; i++) {
            var x = pad.left + (i / (data.length - 1)) * cw;
            var y = rateY(rates[i]);
            if (i === 0) ctx.moveTo(x, y);
            else ctx.lineTo(x, y);
        }
        ctx.stroke();

        ctx.restore();

        var lastCum = cumulative[cumulative.length - 1];
        ctx.fillStyle = CYAN;
        ctx.font = 'bold 24px Arial';
        ctx.textAlign = 'right';
        ctx.textBaseline = 'top';
        ctx.fillText(lastCum.toFixed(1) + ' t', w - pad.right - 10, pad.top + 8);
        ctx.font = '12px Arial';
        ctx.fillText('累计碳排', w - pad.right - 10, pad.top + 36);

        if (data[data.length - 1].carbon_intensity != null) {
            ctx.fillStyle = TEXT_COLOR;
            ctx.font = '12px Arial';
            ctx.fillText('碳强度: ' + data[data.length - 1].carbon_intensity.toFixed(3) + ' kgCO₂/kWh', w - pad.right - 10, pad.top + 56);
        }

        var legendX = pad.left;
        ctx.fillStyle = CYAN;
        ctx.fillRect(legendX, pad.top - 20, 14, 3);
        ctx.fillStyle = TEXT_COLOR;
        ctx.font = '11px Arial';
        ctx.textAlign = 'left';
        ctx.fillText('累计排放(t)', legendX + 18, pad.top - 16);

        ctx.fillStyle = ORANGE;
        ctx.fillRect(legendX + 110, pad.top - 20, 14, 3);
        ctx.fillStyle = TEXT_COLOR;
        ctx.fillText('排放速率(kg/h)', legendX + 128, pad.top - 16);
    };

    Module.drawCarbonStats = function (containerId, data) {
        var container = document.getElementById(containerId);
        if (!container || !data) return;

        var cumEmission = data.cumulative_emission || 0;
        var quota = data.annual_quota || 0;
        var remaining = quota - cumEmission;
        var rate = data.emission_rate || 0;
        var intensity = data.carbon_intensity || 0;

        var cumColor = remaining > 0 ? GREEN : RED;
        var remainColor = remaining > 0 ? GREEN : RED;

        var html = '<div class="carbon-stat-row">';
        html += '<div class="carbon-stat-card"><div class="carbon-stat-value" style="color:' + cumColor + ';">' + cumEmission.toFixed(1) + '</div><div class="carbon-stat-label">累计排放(t)</div></div>';
        html += '<div class="carbon-stat-card"><div class="carbon-stat-value" style="color:' + remainColor + ';">' + remaining.toFixed(1) + '</div><div class="carbon-stat-label">配额剩余(t)</div></div>';
        html += '</div>';
        html += '<div class="carbon-stat-row">';
        html += '<div class="carbon-stat-card"><div class="carbon-stat-value" style="color:' + YELLOW + ';">' + rate.toFixed(1) + '</div><div class="carbon-stat-label">排放速率(kg/h)</div></div>';
        html += '<div class="carbon-stat-card"><div class="carbon-stat-value" style="color:' + CYAN + ';">' + intensity.toFixed(3) + '</div><div class="carbon-stat-label">碳强度(kgCO₂/kWh)</div></div>';
        html += '</div>';

        container.innerHTML = html;
    };

    NS.CarbonPanel = Module;
})(window);
