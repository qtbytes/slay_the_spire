import csv
import json

all_cards = {}
cards = []

with open("./data/cards.csv", encoding="utf-8") as f:
    reader = csv.DictReader(f)

    for r in reader:
        if not r["Type"]:
            cards = []
            all_cards[r["Name"]] = cards
            continue

        # Name,Type,Rarity,Cost,Description,Description (Upgraded)
        card = {
            "Name": r["Name"],
            "Type": r["Type"],
            "Rarity": r["Rarity"],
            "Cost": r["Cost"],
            "Desc": r["Description"],
            "DescPlus": r["Description (Upgraded)"],
        }

        cards.append(card)

for name, cards in all_cards.items():
    # The JSON is embedded by internal/cards, so it must live in that package.
    with open(f"./internal/cards/data/{name}.json", "w", encoding="utf8") as f:
        json.dump(cards, f, indent=2, ensure_ascii=False)

    print(f"{name} cards:", len(cards))
