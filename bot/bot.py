import asyncio

from aiogram import Bot, Dispatcher
from aiogram.filters import Command
from aiogram.types import Message
from bot.config.env import BOT_TOKEN
from bot.handlers.admin_handler import router as admin_router
from bot.service.channel import router as channel_router


TOKEN = BOT_TOKEN

dp = Dispatcher()



# Run the bot
async def main() -> None:
    dp.include_router(admin_router)
    dp.include_router(channel_router)

    bot = Bot(token=str(TOKEN))
    await dp.start_polling(bot)


          