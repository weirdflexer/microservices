// One set of counters per running HTTP application.
export function observeHTTP(service) {
  const counts = Array(6).fill(0);
  const elapsed = Array(6).fill(0);
  return function observe(request, response) {
    const path = request.url.split('?', 1)[0];
    if (path === '/metrics' && request.method === 'GET') {
      const lines = ['# TYPE billiards_http_requests_total counter', '# TYPE billiards_http_duration_seconds_total counter'];
      for (let code = 1; code <= 5; code++) {
        const label = `{status_class="${code}xx"}`;
        lines.push(`billiards_http_requests_total${label} ${counts[code]}`,
                   `billiards_http_duration_seconds_total${label} ${elapsed[code]}`);
      }
      response.writeHead(200, {'content-type': 'text/plain; version=0.0.4'});
      response.end(lines.join('\n') + '\n');
      return true;
    }
    if (path !== '/health' && path !== '/metrics') {
      const start = performance.now();
      response.once('finish', () => {
        const duration = performance.now() - start;
        const code = Math.floor(response.statusCode / 100);
        counts[code]++;
        elapsed[code] += duration / 1000;
        console.log(JSON.stringify({timestamp: new Date().toISOString(), event: 'http_request',
          service, method: request.method, status: response.statusCode, duration_ms: Number(duration.toFixed(3))}));
      });
    }
    return false;
  };
}
