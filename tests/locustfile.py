import os, random
from datetime import datetime, timezone
from locust import HttpUser, task, constant_throughput

class StreamUser(HttpUser):
    wait_time = constant_throughput(float(os.getenv('PER_USER_RPS', '10')))
    @task
    def ingest(self):
        device = random.randrange(200)
        rps = max(0, random.gauss(500, 8))
        if random.random() < .01:
            rps += 150
        self.client.post('/ingest', json={
            'device_id': f'load-{device}',
            'timestamp': datetime.now(timezone.utc).isoformat(),
            'cpu': max(0, min(100, random.gauss(40, 2))), 'rps': rps
        }, name='/ingest')
