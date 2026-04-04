from aiogram import Router
from aiogram.types import InlineKeyboardMarkup, InlineKeyboardButton
from bot.config.env import CHANNEL_ID

router = Router(name="channel_service")


async def send_post_to_channel(name: str, post: dict, bot) -> bool:
    """Send tweet to Telegram channel"""
    try:
        text = f"<b>[𝕏] New tweet from {name}</b>\n\n" f"{post['text'][:4000]}\n\n"
        link = f"https://x.com/{post['author']}/status/{post['id']}"
        keyboard = InlineKeyboardMarkup(
            inline_keyboard=[
                [
                    InlineKeyboardButton(text="View on 𝕏", url=link),
                    InlineKeyboardButton(
                        text="Iran 𝕏 Daily", url=f"https://t.me/IranXDaily"
                    ),
                ]
            ]
        )

        await bot.send_message(
            chat_id=CHANNEL_ID, text=text, parse_mode="HTML", reply_markup=keyboard
        )
        return True
    except Exception as e:
        print(f"Error: {e}")
        return False
