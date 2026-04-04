from aiogram.types import InlineKeyboardMarkup, InlineKeyboardButton


class AdminKeyboard:
    @staticmethod
    def get_keyboard():
        return InlineKeyboardMarkup(
            inline_keyboard=[
                [
                    InlineKeyboardButton(
                        text="Add Account", callback_data="admin:add_account"
                    ),
                    InlineKeyboardButton(
                        text="Delete Account", callback_data="admin:delete_account"
                    ),
                ],
                [
                    InlineKeyboardButton(
                        text="View Accounts", callback_data="admin:view_accounts"
                    )
                ]
            ]
        )
