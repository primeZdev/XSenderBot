import asyncio
from core.db import crud
from core.service.nitter import get_tweets_from_nitter


async def main():
    while True:
        for ac in crud.get_accounts():
            post = get_tweets_from_nitter(ac.username)
            if post:
                # Here you would send the post to the Telegram channel
                print(f"New post from {ac.username}: {post}")

        await asyncio.sleep(60)
