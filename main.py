import asyncio
from bot.bot import main as start_bot
from core.main import main as start_service


async def main():
    print("! Starting XSenderBot...", flush=True)
    
    from bot.bot import main as start_bot
    from core.main import main as start_service
    
    await asyncio.gather(start_bot(), start_service())

if __name__ == "__main__":
    try:
        asyncio.run(main())
    except KeyboardInterrupt:
        print("\nShutting down...", flush=True)