import unittest


def original_cart_fee(net_cents):
    return 0 if net_cents >= 10000 else 600


def original_checkout_total(net_cents):
    return net_cents if net_cents >= 10000 else net_cents + 600


def original_shipping_badge(net_cents):
    return "包邮" if net_cents >= 10000 else "另计运费"


def qualifies_for_free_delivery(net_cents):
    return net_cents >= 10000


def cart_fee(net_cents):
    return 0 if qualifies_for_free_delivery(net_cents) else 600


def checkout_total(net_cents):
    return net_cents + cart_fee(net_cents)


def shipping_badge(net_cents):
    return "包邮" if qualifies_for_free_delivery(net_cents) else "另计运费"


def requires_manual_review(gross_cents):
    return gross_cents >= 10000


class DeliveryPolicyTest(unittest.TestCase):
    def test_every_stage_honors_the_same_delivery_terms(self):
        stages = [
            ("原实现", original_cart_fee, original_checkout_total, original_shipping_badge),
            ("只迁购物车", cart_fee, original_checkout_total, original_shipping_badge),
            ("三个入口已迁移", cart_fee, checkout_total, shipping_badge),
        ]
        cases = [
            (0, 600, 600, "另计运费"),
            (9999, 600, 10599, "另计运费"),
            (10000, 0, 10000, "包邮"),
            (10001, 0, 10001, "包邮"),
        ]
        for stage, fee, total, badge in stages:
            for net_cents, expected_fee, expected_total, expected_badge in cases:
                with self.subTest(stage=stage, net_cents=net_cents):
                    self.assertEqual(fee(net_cents), expected_fee)
                    self.assertEqual(total(net_cents), expected_total)
                    self.assertEqual(badge(net_cents), expected_badge)

    def test_discount_changes_shipping_but_not_finance_review(self):
        gross_cents = 10000
        net_cents = gross_cents - 1
        self.assertTrue(requires_manual_review(gross_cents))
        self.assertFalse(requires_manual_review(9999))
        self.assertEqual(cart_fee(net_cents), 600)


if __name__ == "__main__":
    unittest.main()
