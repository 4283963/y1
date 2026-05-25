import json
import time
import random
import threading
import logging
import sys
from datetime import datetime

import requests

logging.basicConfig(
    level=logging.INFO,
    format="%(asctime)s [%(levelname)s] %(message)s",
    stream=sys.stdout,
)
logger = logging.getLogger("bee-agent")

BEE_SERVICE_URL = "http://localhost:8080/api/hive-data"

HIVE_COUNT = 9
SEND_INTERVAL = 3

BASE_TEMPERATURE = 34.5
BASE_HUMIDITY = 65.0
BASE_WEIGHT = 45.0


class HiveSimulator:
    def __init__(self, hive_id: int):
        self.hive_id = f"HIVE-{hive_id:02d}"
        self.temperature = BASE_TEMPERATURE + random.uniform(-1, 1)
        self.humidity = BASE_HUMIDITY + random.uniform(-5, 5)
        self.weight = BASE_WEIGHT + random.uniform(-5, 5)
        self.temp_falling = False
        self.fall_start_time = 0

    def trigger_anomaly(self):
        if not self.temp_falling and random.random() < 0.02:
            self.temp_falling = True
            self.fall_start_time = time.time()
            logger.warning(f"{self.hive_id} 触发异常！温度开始骤降，可能蜜蜂逃跑或蜂箱破损！")

    def tick(self):
        self.trigger_anomaly()

        if self.temp_falling:
            self.temperature -= random.uniform(0.3, 0.8)
            self.humidity -= random.uniform(0.5, 1.5)
            self.weight -= random.uniform(0.1, 0.3)
            if time.time() - self.fall_start_time > random.uniform(30, 60):
                self.temp_falling = False
                logger.info(f"{self.hive_id} 异常状态结束")
        else:
            self.temperature += random.uniform(-0.2, 0.2)
            self.temperature = max(30, min(38, self.temperature))
            self.humidity += random.uniform(-1, 1)
            self.humidity = max(50, min(80, self.humidity))
            self.weight += random.uniform(-0.05, 0.1)

        return {
            "hive_id": self.hive_id,
            "temperature": round(self.temperature, 2),
            "humidity": round(self.humidity, 2),
            "weight": round(self.weight, 2),
            "timestamp": datetime.utcnow().isoformat() + "Z",
            "alert": self.temp_falling,
        }


def send_data(hive: HiveSimulator):
    while True:
        data = hive.tick()
        try:
            resp = requests.post(BEE_SERVICE_URL, json=data, timeout=5)
            if resp.status_code == 200:
                logger.info(
                    f"{data['hive_id']} -> "
                    f"温度:{data['temperature']}°C 湿度:{data['humidity']}% 重量:{data['weight']}kg"
                    f"{' ⚠️ 报警!' if data['alert'] else ''}"
                )
            else:
                logger.error(f"{data['hive_id']} 发送失败: {resp.status_code}")
        except requests.RequestException as e:
            logger.error(f"{data['hive_id']} 连接失败: {e}")
        time.sleep(SEND_INTERVAL)


def main():
    hives = [HiveSimulator(i + 1) for i in range(HIVE_COUNT)]
    logger.info(f"启动 {HIVE_COUNT} 个蜂箱模拟器，发送间隔 {SEND_INTERVAL}s")
    threads = []
    for hive in hives:
        t = threading.Thread(target=send_data, args=(hive,), daemon=True)
        t.start()
        threads.append(t)
    try:
        while True:
            time.sleep(1)
    except KeyboardInterrupt:
        logger.info("bee-agent 已停止")


if __name__ == "__main__":
    main()
