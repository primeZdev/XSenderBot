from datetime import datetime
from .engin import Base
from sqlalchemy import Column, DateTime, Integer, String, Boolean, BigInteger


class Acounts(Base):
    __tablename__ = "Xacounts"

    username = Column(String, primary_key=True, index=True, nullable=False)
    name = Column(String, nullable=True)
    tweet_catch = Column(Integer, nullable=True, default=0)


class Posts(Base):
    __tablename__ = "Xposts"

    postsID = Column(String, primary_key=True, index=True)
    username = Column(String, nullable=False)
    catch_at = Column(DateTime, default=datetime.date)
