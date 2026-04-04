import asyncio
from core.db import crud
from core.service.nitter import get_tweets_from_nitter
from bot.service.channel import send_post_to_channel
from bot.loader import bot
from bot.config.env import TIME_TO_SLEEP


async def main():
    while True:
        for ac in crud.get_accounts():
            post = get_tweets_from_nitter(ac.username)
            if post and post["id"] != ac.last_post_id:
                send_post = await send_post_to_channel(ac.name, post, bot)
                if send_post:
                    crud.update_last_post_id(ac.username, post["id"])

        await asyncio.sleep(TIME_TO_SLEEP)
