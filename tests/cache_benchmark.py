import os
from locust import FastHttpUser, task, constant_throughput

CACHE = os.getenv("CACHE_MODE", "0")

class CacheBenchmark(FastHttpUser):
    wait_time = constant_throughput(10)

    @task
    def analyze(self):
        self.client.get(
            f"/analyze?device_id=cache-test&cache={CACHE}",
            name=f"/analyze cache={CACHE}"
        )
