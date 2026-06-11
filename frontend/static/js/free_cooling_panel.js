(function (global) {
    var NS = global.CoolingPlatform = global.CoolingPlatform || {};
    var Module = {};

    var GREEN = '#00e676';
    var YELLOW = '#ffd600';
    var RED = '#ff1744';

    Module.drawFreeCoolingPanel = function (containerId, data) {
        var container = document.getElementById(containerId);
        if (!container || !data) return;

        var html = '';

        var statusColor = RED;
        var statusText = '机械制冷';
        if (data.current_mode === 'free_cooling') {
            statusColor = GREEN;
            statusText = '自然冷却';
        } else if (data.current_mode === 'partial') {
            statusColor = YELLOW;
            statusText = '混合模式';
        } else if (data.is_free_cooling_viable) {
            statusColor = YELLOW;
            statusText = '可切换';
        }

        html += '<div class="free-cooling-card">';
        html += '<div class="free-cooling-card-title">自然冷却状态</div>';
        html += '<div class="free-cooling-stat"><span class="free-cooling-stat-label">当前模式</span><span class="free-cooling-stat-value" style="color:' + statusColor + ';">' + statusText + '</span></div>';
        html += '<div class="free-cooling-stat"><span class="free-cooling-stat-label">室外湿球温度</span><span class="free-cooling-stat-value">' + (data.outdoor_wet_bulb_temp != null ? data.outdoor_wet_bulb_temp.toFixed(1) + ' °C' : '-') + '</span></div>';
        html += '<div class="free-cooling-stat"><span class="free-cooling-stat-label">冷却水回水温度</span><span class="free-cooling-stat-value">' + (data.cooling_water_return_temp != null ? data.cooling_water_return_temp.toFixed(1) + ' °C' : '-') + '</span></div>';
        html += '<div class="free-cooling-stat"><span class="free-cooling-stat-label">逼近温度</span><span class="free-cooling-stat-value">' + (data.approach_temp != null ? data.approach_temp.toFixed(1) + ' °C' : '-') + '</span></div>';
        html += '</div>';

        html += '<div class="free-cooling-card">';
        html += '<div class="free-cooling-card-title">冷却建议</div>';
        html += '<div class="free-cooling-stat"><span class="free-cooling-stat-label">推荐模式</span><span class="free-cooling-stat-value">' + (data.recommended_mode === 'free_cooling' ? '自然冷却' : (data.recommended_mode === 'partial' ? '混合模式' : '机械制冷')) + '</span></div>';
        html += '</div>';

        html += '<div class="free-cooling-card">';
        html += '<div class="free-cooling-card-title">预估节能</div>';
        html += '<div class="free-cooling-stat"><span class="free-cooling-stat-label">预计节省功率</span><span class="free-cooling-stat-value" style="color:' + GREEN + ';">' + (data.estimated_saving_kw != null ? data.estimated_saving_kw.toFixed(1) + ' kW' : '-') + '</span></div>';
        html += '<div class="free-cooling-stat"><span class="free-cooling-stat-label">节能比例</span><span class="free-cooling-stat-value" style="color:' + GREEN + ';">' + (data.estimated_saving_pct != null ? data.estimated_saving_pct.toFixed(1) + '%' : '-') + '</span></div>';
        html += '<button class="free-cooling-switch-btn"' + (!data.is_free_cooling_viable ? ' disabled' : '') + ' onclick="CoolingPlatform.FreeCoolingPanel.switchFreeCooling()">切换至自然冷却</button>';
        html += '</div>';

        container.innerHTML = html;
    };

    Module.switchFreeCooling = function () {
        fetch('/api/free-cooling/switch', { method: 'POST' })
            .then(function (res) {
                if (!res.ok) throw new Error(res.statusText);
                return res.json();
            })
            .then(function () {})
            .catch(function () {});
    };

    NS.FreeCoolingPanel = Module;
})(window);
