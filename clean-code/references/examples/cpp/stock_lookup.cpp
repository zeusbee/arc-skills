#include <cassert>
#include <iostream>
#include <map>
#include <string>

using Inventory = std::map<std::string, int>;

int stockBefore(Inventory& inventory, const std::string& sku) {
    return inventory[sku];
}

int stockAfter(const Inventory& inventory, const std::string& sku) {
    const auto item = inventory.find(sku);
    return item == inventory.end() ? 0 : item->second;
}

int main() {
    const Inventory initial{{"listed", 4}};
    Inventory before = initial;
    Inventory after = initial;
    const int beforeMissing = stockBefore(before, "unlisted");
    const int afterMissing = stockAfter(after, "unlisted");

    assert(beforeMissing == 0 && afterMissing == 0);
    assert(before.at("unlisted") == 0 && after == initial);
    assert(stockAfter(after, "listed") == 4);
    std::cout << "missing lookup: before size=" << before.size()
              << ", after size=" << after.size() << '\n';
}
