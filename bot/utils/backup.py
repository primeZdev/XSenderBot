import os
from aiogram.types import FSInputFile
from datetime import datetime
from bot.loader import bot
from bot.utils.logger import logger


async def send_db(chat_id):
    db_path = os.path.join(
        os.path.dirname(__file__), "..", "..", "data", "xsenderbot.db"
    )
    file = FSInputFile(db_path)

    try:
        await bot.send_document(
            chat_id,
            file,
            caption=f"Backup generated on [{datetime.now().strftime('%Y-%m-%d %H:%M:%S')}].\nHere is the backup of the database.",
        )
        logger.info(f"Sent database backup to chat_id: {chat_id}")
    except Exception as e:
        logger.error(f"Failed to send database backup: {e}")
        await bot.send_message(
            chat_id, "❌ Failed to send database backup. Please try again later."
        )
