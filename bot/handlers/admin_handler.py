from aiogram import Router, F
from aiogram.filters import Command, StateFilter
from aiogram.types import (
    Message,
    CallbackQuery,
    InlineKeyboardMarkup,
    InlineKeyboardButton,
)
from aiogram.fsm.context import FSMContext
from aiogram.fsm.state import State, StatesGroup

from bot.config.env import ADMINS_IDS
from bot.keyboards.admin_keyboard import AdminKeyboard
from core.db.engin import Base
from core.db import crud

router = Router(name="admin_panel")

router.message.filter(lambda msg: msg.from_user.id in ADMINS_IDS)
router.callback_query.filter(lambda call: call.from_user.id in ADMINS_IDS)


class AdminStates(StatesGroup):
    waiting_username = State()
    waiting_name = State()
    waiting_username_delete = State()


@router.message(Command("start"))
async def admin_panel(message: Message):
    await message.answer(
        text="<b>Welcome to the Admin Panel!\nPlease choose an action:</b>",
        reply_markup=AdminKeyboard.get_keyboard(),
        parse_mode="HTML",
    )


@router.callback_query(F.data == "admin:add_account")
async def add_account_callback(call: CallbackQuery, state: FSMContext):
    await call.message.answer("Enter the username of the account to add:")
    await state.set_state(AdminStates.waiting_username)


@router.message(AdminStates.waiting_username)
async def process_username(message: Message, state: FSMContext):
    username = message.text.strip()
    await state.update_data(username=username)
    await message.answer("Enter a name for this account:")
    await state.set_state(AdminStates.waiting_name)


@router.message(AdminStates.waiting_name)
async def process_name(message: Message, state: FSMContext):
    name = message.text.strip()
    username = (await state.get_data())["username"]
    crud.add_account(username, name)
    await message.answer(f"Account '{username}' has been added with name '{name}'.")
    await state.clear()


@router.callback_query(F.data == "admin:delete_account")
async def delete_account_callback(call: CallbackQuery, state: FSMContext):
    await call.message.answer("Enter the username of the account to delete:")
    await state.set_state(AdminStates.waiting_username_delete)


@router.message(AdminStates.waiting_username_delete)
async def process_delete_username(message: Message, state: FSMContext):
    username = message.text.strip()
    if crud.delete_account(username):
        await message.answer(f"Account '{username}' has been deleted.")
        await state.clear()
    else:
        await message.answer(f"Account '{username}' not found.")
    await state.clear()


@router.callback_query(F.data == "admin:view_accounts")
async def view_accounts_callback(call: CallbackQuery):
    accounts = crud.get_accounts()
    if accounts:
        account_list = "\n".join([f"- {account.username}" for account in accounts])
        await call.message.answer(
            f"<b>Current Accounts:</b>\n{account_list}", parse_mode="HTML"
        )
    else:
        await call.message.answer("No accounts found.")


