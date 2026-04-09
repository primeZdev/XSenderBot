from .engin import Base
from sqlalchemy import Column, Integer, String


class Accounts(Base):
    __tablename__ = "Xaccounts"

    username = Column(String, primary_key=True, index=True, nullable=False)
    name = Column(String, nullable=True)
    tweet_catch = Column(Integer, nullable=True, default=0)
    last_post_id = Column(String, nullable=True)
    last_post = Column(String, nullable=True)
