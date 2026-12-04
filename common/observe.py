"""HTTP RED metrics and JSON access events for the four FastAPI services."""

import json
from datetime import datetime, timezone
from time import perf_counter

from fastapi.responses import PlainTextResponse


def observe_http(app, name):
    counts = [0] * 6
    elapsed = [0.0] * 6

    @app.get("/metrics", include_in_schema=False)
    async def metrics():
        lines = ["# TYPE billiards_http_requests_total counter",
                 "# TYPE billiards_http_duration_seconds_total counter"]
        for code in range(1, 6):
            label = f'{{status_class="{code}xx"}}'
            lines.append(f"billiards_http_requests_total{label} {counts[code]}")
            lines.append(f"billiards_http_duration_seconds_total{label} {elapsed[code]}")
        return PlainTextResponse("\n".join(lines) + "\n", media_type="text/plain; version=0.0.4")

    @app.middleware("http")
    async def access(request, call_next):
        if request.url.path in ("/metrics", "/health"):
            return await call_next(request)
        start = perf_counter()
        status = 500
        try:
            response = await call_next(request)
            status = response.status_code
            return response
        finally:
            duration = perf_counter() - start
            counts[status // 100] += 1
            elapsed[status // 100] += duration
            print(json.dumps(dict(timestamp=datetime.now(timezone.utc).isoformat(),
                                  event="http_request", service=name, method=request.method,
                                  status=status, duration_ms=round(duration * 1000, 3))), flush=True)
