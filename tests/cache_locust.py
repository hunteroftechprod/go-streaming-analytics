import os
from locust import HttpUser, task, constant_throughput
class CacheUser(HttpUser):
    wait_time = constant_throughput(10)
    @task
    def analyze(self):
        self.client.get('/analyze', params={'device_id':'cache-test','cache':os.getenv('CACHE','1')}, name='/analyze')
