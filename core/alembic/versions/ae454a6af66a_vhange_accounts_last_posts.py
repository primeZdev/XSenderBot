"""vhange accounts last posts

Revision ID: ae454a6af66a
Revises: 005f83223f4d
Create Date: 2026-04-06 11:25:53.617771

"""

from typing import Sequence, Union

from alembic import op
import sqlalchemy as sa


# revision identifiers, used by Alembic.
revision: str = "ae454a6af66a"
down_revision: Union[str, Sequence[str], None] = "005f83223f4d"
branch_labels: Union[str, Sequence[str], None] = None
depends_on: Union[str, Sequence[str], None] = None


def upgrade() -> None:
    # rename table
    op.rename_table("Xacounts", "Xaccounts")

    # add new column
    op.add_column("Xaccounts", sa.Column("last_post", sa.String(), nullable=True))


def downgrade() -> None:
    op.add_column("Xaccounts", sa.Column("last_post_id", sa.String(), nullable=True))

    op.execute(
        """
    UPDATE Xaccounts
    SET last_post_id = json_extract(last_posts, '$[0]')
    WHERE last_posts IS NOT NULL
    """
    )

    op.drop_column("Xaccounts", "last_posts")

    op.rename_table("Xaccounts", "Xacounts")
