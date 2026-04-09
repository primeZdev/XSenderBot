from aiogram import Router, F
from aiogram.filters import Command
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
from core.db import crud

router = Router(name="admin_panel")

router.message.filter(lambda msg: msg.from_user.id in ADMINS_IDS)
router.callback_query.filter(lambda call: call.from_user.id in ADMINS_IDS)


class AdminStates(StatesGroup):
    waiting_username = State()
    waiting_name = State()
    waiting_username_delete = State()
    waiting_username_edit = State()
    waiting_new_name = State()
    waiting_for_confirmation = State()


@router.message(Command("start"))
async def admin_panel(message: Message):
    await message.answer(
        text="<b>Welcome to the Admin Panel, Please choose an action:</b>",
        reply_markup=AdminKeyboard.get_keyboard(),
        parse_mode="HTML",
    )


@router.callback_query(F.data == "admin:add_account")
async def add_account_callback(call: CallbackQuery, state: FSMContext):
    await call.message.answer("1. Enter the username of the account to add:")
    await state.set_state(AdminStates.waiting_username)


@router.message(AdminStates.waiting_username)
async def process_username(message: Message, state: FSMContext):
    username = message.text.strip()
    await state.update_data(username=username)
    await message.answer("2. Enter a name for this account:")
    await state.set_state(AdminStates.waiting_name)


@router.message(AdminStates.waiting_name)
async def process_name(message: Message, state: FSMContext):
    name = message.text.strip()
    username = (await state.get_data())["username"]
    crud.add_account(username, name)
    await message.answer(
        f"Account '{username}' has been added with name '{name}'.",
        reply_markup=AdminKeyboard.get_keyboard(),
    )
    await state.clear()


@router.callback_query(F.data == "admin:delete_account")
async def delete_account_callback(call: CallbackQuery, state: FSMContext):
    await call.message.answer("1. Enter the username of the account to delete:")
    await state.set_state(AdminStates.waiting_username_delete)


@router.message(AdminStates.waiting_username_delete)
async def process_delete_username(message: Message, state: FSMContext):
    username = message.text.strip()
    await state.update_data(username=username)
    await message.answer(
        f"Are you sure you want to delete the account '{username}'?",
        reply_markup=InlineKeyboardMarkup(
            inline_keyboard=[
                [
                    InlineKeyboardButton(
                        text="Yes", callback_data="admin:confirm_delete"
                    )
                ],
                [InlineKeyboardButton(text="No", callback_data="admin:cancel_delete")],
            ]
        ),
    )


@router.callback_query(F.data == "admin:confirm_delete")
async def confirm_delete_callback(call: CallbackQuery, state: FSMContext):
    username = (await state.get_data())["username"]
    if crud.delete_account(username):
        await call.message.answer(
            f"✅ Account '{username}' has been deleted.",
            reply_markup=AdminKeyboard.get_keyboard(),
        )
        await state.clear()
    else:
        await call.message.answer(
            f"❌ Account '{username}' not found.",
            reply_markup=AdminKeyboard.get_keyboard(),
        )
    await state.clear()


@router.callback_query(F.data == "admin:cancel_delete")
async def cancel_delete_callback(call: CallbackQuery, state: FSMContext):
    await call.message.answer(
        "ℹ️ Delete operation cancelled.", reply_markup=AdminKeyboard.get_keyboard()
    )
    await state.clear()


@router.callback_query(F.data == "admin:view_accounts")
async def view_accounts_callback(call: CallbackQuery):
    accounts = crud.get_accounts()
    if accounts:
        total_accounts = len(accounts)
        account_list = "\n".join(
            [f"- ({account.username}): #{account.name}" for account in accounts]
        )
        await call.message.answer(
            f"<b>👤 Current Accounts ({total_accounts}):</b>\n{account_list}",
            parse_mode="HTML",
            reply_markup=AdminKeyboard.get_keyboard(),
        )
    else:
        await call.message.answer("No accounts found.")


@router.callback_query(F.data == "admin:edit_account")
async def edit_account_callback(call: CallbackQuery, state: FSMContext):
    await call.message.answer(
        "1. Enter the username of the account to edit:",
        reply_markup=AdminKeyboard.get_cancel_keyboard(),
    )
    await state.set_state(AdminStates.waiting_username_edit)


@router.message(AdminStates.waiting_username_edit)
async def process_edit_username(message: Message, state: FSMContext):
    username = message.text.strip()
    if crud.get_account_by_username(username) is None:
        await message.answer(
            f"❌ Account '{message.text.strip()}' not found. Please enter a valid username or cancel.",
            reply_markup=AdminKeyboard.get_cancel_keyboard(),
        )
        return
    await state.update_data(username=username)
    await message.answer(
        "2. Enter the new name for this account:",
        reply_markup=AdminKeyboard.get_cancel_keyboard(),
    )
    await state.set_state(AdminStates.waiting_new_name)


@router.message(AdminStates.waiting_new_name)
async def process_new_name(message: Message, state: FSMContext):
    new_name = message.text.strip()
    username = (await state.get_data())["username"]
    account = crud.get_account_by_username(username)
    if account:
        account.name = new_name
        crud.db.commit()
        await message.answer(
            f"✅ Account '{username}' has been updated with new name '{new_name}'.",
            reply_markup=AdminKeyboard.get_keyboard(),
        )
    else:
        await message.answer(
            f"❌ Account '{username}' not found.",
            reply_markup=AdminKeyboard.get_keyboard(),
        )
    await state.clear()


@router.callback_query(F.data == "admin:cancel")
async def cancel_operation_callback(call: CallbackQuery, state: FSMContext):
    await call.message.answer(
        "ℹ️ Operation cancelled.", reply_markup=AdminKeyboard.get_keyboard()
    )
    await state.clear()


@router.callback_query(F.data == "admin:get_backup")
async def get_backup_from_db(call: CallbackQuery):
    from bot.utils.backup import send_db

    await send_db(chat_id=call.from_user.id)
