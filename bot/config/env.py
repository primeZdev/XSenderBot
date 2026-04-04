import os
from dotenv import load_dotenv
from pathlib import Path

env_path = Path(__file__).parent.parent.parent / ".env"
load_dotenv(dotenv_path=env_path)

BOT_TOKEN = os.getenv("BOT_TOKEN")
ADMINS_IDS = list(map(int, os.getenv("ADMINS_IDS", "").split(",")))
CHANNEL_ID = int(os.getenv("CHANNEL_ID"))
TIME_TO_SLEEP = int(os.getenv("TIME_TO_SLEEP", 1800))
