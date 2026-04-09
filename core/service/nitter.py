import feedparser
import requests
import re

from core.logger import logger

NITTER_INSTANCES = [
    "https://nitter.net",
    # "https://nitter.poast.org",
    # "https://nitter.lovvin.com",
    # "https://nitter.kavin.rocks",
    # "https://nitter.unixfox.eu",
    # "https://nitter.mint.lgbt",
]


def get_tweets_from_nitter(username) -> dict:
    for instance in NITTER_INSTANCES:
        rss_url = f"{instance}/{username}/rss"

        try:
            headers = {
                "User-Agent": "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36"
            }

            response = requests.get(rss_url, headers=headers, timeout=10)

            if response.status_code == 200:
                feed = feedparser.parse(response.content)

                if feed.entries:
                    entry = feed.entries[0]

                    text = entry.title
                    if "on X:" in text:
                        text = text.split("on X:")[1].strip()

                    media_urls = []

                    img_matches = re.findall(
                        r'<img src="([^"]*media%2F[^"]+)"', entry.summary
                    )
                    for img_url in img_matches:
                        if "media%2F" in img_url:
                            image_code = img_url.split("media%2F")[-1].split(".")[0]
                            direct_url = f"https://pbs.twimg.com/media/{image_code}?format=jpg&name=large"
                            media_urls.append(direct_url)
                    logger.info(f"Fetched tweet from {username} using {instance}")
                    return {
                        "id": entry.id.split("/")[-1],
                        "text": text,
                        "date": entry.published,
                        "link": entry.link,
                        "author": username,
                        "images": media_urls,
                    }
        except Exception as e:
            logger.error(f"Error with {instance}: {e}")
            continue

    return None
