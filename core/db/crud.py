from core.db.model import Accounts
from core.db.engin import get_db

db = next(get_db())


def add_account(username: str, name: str = None):
    account = Accounts(username=username, name=name)
    db.add(account)
    db.commit()
    db.refresh(account)
    return account


def delete_account(username: str):
    account = db.query(Accounts).filter(Accounts.username == username).first()
    if account:
        db.delete(account)
        db.commit()
        return True
    return False


def get_accounts():
    return db.query(Accounts).all()


def get_account_by_username(username: str):
    return db.query(Accounts).filter(Accounts.username == username).first()


def update_last_post(username: str, post_id: str, text: str = None):
    account = db.query(Accounts).filter(Accounts.username == username).first()

    if not account:
        return False

    account.last_post_id = post_id
    account.last_post = text
    account.tweet_catch += 1

    db.commit()
    return True
