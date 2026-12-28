import unittest


def invoice_labels_before(orders, default_currency):
    currency = default_currency
    labels = []
    for order in orders:
        if order.get("currency"):
            currency = order["currency"]
        labels.append(f'{currency} {order["amount"]}')
    return labels


def invoice_labels_after(orders, default_currency):
    labels = []
    for order in orders:
        currency = order.get("currency") or default_currency
        labels.append(f'{currency} {order["amount"]}')
    return labels


class InvoiceLabelTest(unittest.TestCase):
    def test_each_order_selects_its_own_currency(self):
        override = {"amount": 10, "currency": "USD"}
        cases = [
            ([], [], []),
            ([override], ["USD 10"], ["USD 10"]),
            ([override, {"amount": 20}], ["USD 10", "USD 20"], ["USD 10", "CNY 20"]),
            ([{"amount": 5, "currency": ""}], ["CNY 5"], ["CNY 5"]),
        ]
        for orders, old_labels, expected in cases:
            with self.subTest(orders=orders):
                self.assertEqual(invoice_labels_before(orders, "CNY"), old_labels)
                self.assertEqual(invoice_labels_after(orders, "CNY"), expected)


if __name__ == "__main__":
    unittest.main()
