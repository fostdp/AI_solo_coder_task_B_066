(function (global) {
    var NS = global.CoolingPlatform = global.CoolingPlatform || {};
    var Module = {};

    Module.drawFoulingList = function (containerId, foulingData) {
        var container = document.getElementById(containerId);
        if (!container) return;
        if (!foulingData || !foulingData.length) {
            container.innerHTML = '<div style="text-align:center;color:#90a4ae;padding:20px;">暂无结垢预警</div>';
            return;
        }

        var html = '';
        foulingData.forEach(function (item) {
            var urgencyClass = item.urgency === 'high' ? 'high' : 'medium';
            var urgencyText = item.urgency === 'high' ? '紧急' : '一般';
            html += '<div class="fouling-card">';
            html += '<div class="fouling-card-title">' + (item.device_name || item.device_id || '') + '</div>';
            html += '<div class="fouling-card-desc">效率下降: ' + (item.efficiency_drop != null ? item.efficiency_drop.toFixed(1) + '%' : '-') + '</div>';
            html += '<span class="fouling-card-urgency ' + urgencyClass + '">' + urgencyText + '</span>';
            html += '</div>';
        });

        container.innerHTML = html;
    };

    NS.CDUFoulingPanel = Module;
})(window);
