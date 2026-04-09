from aiogram import Bot, Dispatcher
from bot.config.env import BOT_TOKEN
from bot.handlers.admin_handler import router as admin_router
from bot.service.channel import router as channel_router
from bot.utils.logger import logger


TOKEN = BOT_TOKEN

dp = Dispatcher()



# Run the bot
async def main() -> None:
    logger.info("Starting XSenderBot...")
    dp.include_router(admin_router)
    dp.include_router(channel_router)

    bot = Bot(token=str(TOKEN))
    await dp.start_polling(bot)


          