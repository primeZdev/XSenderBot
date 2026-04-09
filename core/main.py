import asyncio
from core.db import crud
from core.service.nitter import get_tweets_from_nitter
from core.logger import logger
from bot.service.channel import send_post_to_channel
from bot.loader import bot
from bot.config.env import TIME_TO_SLEEP


async def process_account(ac):
    post = get_tweets_from_nitter(ac.username)

    if not post:
        return

    if post["id"] == ac.last_post_id or post["text"] == ac.last_post:
        return

    send_post = await send_post_to_channel(ac.name, post, bot)

    if send_post:
        crud.update_last_post(ac.username, post["id"], post["text"])


async def main():
    while True:
        for ac in crud.get_accounts():
            await process_account(ac)

        logger.info("Checked for new posts(tweets).")

        await asyncio.sleep(TIME_TO_SLEEP)