(function (global) {
    var NS = global.CoolingPlatform = global.CoolingPlatform || {};
    var Module = {};

    Module.drawLifePredictionList = function (containerId, predictions) {
        var container = document.getElementById(containerId);
        if (!container) return;
        if (!predictions || !predictions.length) {
            container.innerHTML = '<div style="text-align:center;color:#90a4ae;padding:20px;">暂无寿命预测</div>';
            return;
        }

        var html = '';
        predictions.forEach(function (item) {
            var lifePct = item.life_remaining_pct != null ? item.life_remaining_pct : (item.remaining_hours && item.total_hours ? (item.remaining_hours / item.total_hours) * 100 : 0);
            var barClass = lifePct > 40 ? 'green' : (lifePct > 20 ? 'yellow' : 'red');
            html += '<div class="life-prediction-item">';
            html += '<div class="life-prediction-name">' + (item.device_name || item.device_id || '') + '</div>';
            html += '<div class="life-bar-container"><div class="life-bar ' + barClass + '" style="width:' + Math.max(0, Math.min(100, lifePct)).toFixed(1) + '%;"></div></div>';
            html += '<div class="life-prediction-info">剩余: ' + (item.remaining_hours != null ? item.remaining_hours.toFixed(0) + ' h' : '-') + ' (' + lifePct.toFixed(1) + '%)</div>';
            html += '</div>';
        });

        container.innerHTML = html;
    };

    NS.LifePredictionPanel = Module;
})(window);
