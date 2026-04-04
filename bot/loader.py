from aiogram import Bot, Dispatcher
from bot.config.env import BOT_TOKEN

bot = Bot(token=BOT_TOKEN)
dp = Dispatcher()