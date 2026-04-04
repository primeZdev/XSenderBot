from core.db.model import Acounts
from core.db.engin import get_db

db = next(get_db())


def add_account(username: str, name: str = None):
    account = Acounts(username=username, name=name)
    db.add(account)
    db.commit()
    db.refresh(account)
    return account


def delete_account(username: str):
    account = db.query(Acounts).filter(Acounts.username == username).first()
    if account:
        db.delete(account)
        db.commit()
        return True
    return False


def get_accounts():
    return db.query(Acounts).all()

def update_last_post_id(username: str, post_id: str):
    account = db.query(Acounts).filter(Acounts.username == username).first()
    if account:
        account.last_post_id = post_id
        db.commit()
        return True
    return False