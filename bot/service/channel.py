from aiogram.types import InputMediaPhoto
from aiogram import Router
from aiogram.types import InlineKeyboardMarkup, InlineKeyboardButton
from bot.config.env import CHANNEL_ID
from bot.utils.logger import logger

router = Router(name="channel_service")


async def send_post_to_channel(name: str, post: dict, bot) -> bool:
    try:
        text = f"<b>◟𝕏◝ | New tweet from: #{name}</b>\n ↳ {post['date']}\n\n{post['text'][:4000]}\n\n"
        link = f"https://x.com/{post['author']}/status/{post['id']}"

        keyboard = InlineKeyboardMarkup(
            inline_keyboard=[
                [
                    InlineKeyboardButton(text="View on 𝕏", url=link),
                    InlineKeyboardButton(
                        text="Iran 𝕏 Daily", url="https://t.me/IranXDaily"
                    ),
                ],
            ]
        )

        images = post.get("images", [])

        if images:
            await bot.send_photo(
                chat_id=CHANNEL_ID,
                photo=images[0],
                caption=text,
                parse_mode="HTML",
                reply_markup=keyboard
            )
            
            if len(images) > 1:
                media_group = [InputMediaPhoto(media=img_url) for img_url in images[1:10]]
                await bot.send_media_group(chat_id=CHANNEL_ID, media=media_group)

        else:
            await bot.send_message(
                chat_id=CHANNEL_ID,
                text=text,
                parse_mode="HTML",
                reply_markup=keyboard,
                disable_web_page_preview=False,
            )
            logger.info(f"Post sent to channel => [{name}:{post['id']}]")
        return True
    except Exception as e:
        logger.error(f"Error sending post to channel: {e}")
        return False
