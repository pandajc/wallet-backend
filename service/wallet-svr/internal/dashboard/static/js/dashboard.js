(function() {
  var eventLog = document.getElementById('event-log');
  if (!eventLog) return;

  var maxEvents = 100;

  function formatTime(ts) {
    var d = new Date(ts);
    return d.toLocaleTimeString();
  }

  function escapeHtml(s) {
    var div = document.createElement('div');
    div.appendChild(document.createTextNode(s));
    return div.innerHTML;
  }

  function appendEvent(evt) {
    var line = document.createElement('div');
    line.className = 'event-line';

    var statusClass = evt.status === 'success' ? 'success' : 'failed';
    var statusText = evt.status === 'success' ? 'OK' : 'FAIL';

    line.innerHTML =
      '<span class="time">' + formatTime(evt.timestamp) + '</span>' +
      '<span class="tx-type">[' + escapeHtml(evt.tx_type) + ']</span>' +
      '<span class="action">[' + escapeHtml(evt.action) + ']</span>' +
      '<span class="from">' + escapeHtml(evt.from) + '</span>' +
      '<span class="arrow">-></span>' +
      '<span class="to">' + escapeHtml(evt.to) + '</span>' +
      '<span class="amount">' + escapeHtml(evt.amount) + '</span>' +
      '<span class="token">' + escapeHtml(evt.token) + '</span>' +
      '<span class="' + statusClass + '">' + statusText + '</span>';

    eventLog.insertBefore(line, eventLog.firstChild);

    while (eventLog.children.length > maxEvents) {
      eventLog.removeChild(eventLog.lastChild);
    }
  }

  function connectSSE() {
    var source = new EventSource('/api/events');
    source.onmessage = function(e) {
      try {
        var evt = JSON.parse(e.data);
        appendEvent(evt);
      } catch(err) {}
    };
    source.onerror = function() {
      source.close();
      setTimeout(connectSSE, 3000);
    };
  }

  connectSSE();
})();
