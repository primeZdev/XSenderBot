import feedparser
import requests

NITTER_INSTANCES = [
    "https://nitter.net",
    "https://nitter.poast.org",
    "https://nitter.lovvin.com",
    "https://nitter.kavin.rocks",
    "https://nitter.unixfox.eu",
    "https://nitter.mint.lgbt",
]


def get_tweets_from_nitter(username):
    for instance in NITTER_INSTANCES:
        rss_url = f"{instance}/{username}/rss"

        try:
            print(f"Trying: {instance}...")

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

                    tweet = {
                        "id": entry.id.split("/")[-1] if "/" in entry.id else entry.id,
                        "text": text,
                        "date": entry.published,
                        "link": entry.link,
                        "author": username,
                    }

                    print(f"✅ Success from: {instance}")
                    return tweet
                else:
                    print(f"❌ No tweets found from: {instance}")

            else:
                print(f"❌ HTTP {response.status_code} from: {instance}")

        except Exception as e:
            print(f"❌ Error from {instance}: {e}")
            continue

    print(f"❌ All instances failed for @{username}")
    return None
