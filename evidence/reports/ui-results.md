# UI Test Results (Playwright)

Run at: 2026-12-16T12:14:34.843Z

| ID | Test | standard_user | problem_user | error_user |
|---|---|---|---|---|
| UI-01 | Valid login opens the products page | ✅ PASS | ✅ PASS | ✅ PASS |
| UI-02 | Wrong password shows an error and stays on login (negative) | ✅ PASS | ✅ PASS | ❌ FAIL |
| UI-03 | Empty username shows "Username is required" (negative) | ✅ PASS | ✅ PASS | ✅ PASS |
| UI-04 | Sort by price low to high orders products correctly | ✅ PASS | ❌ FAIL | ❌ FAIL |
| UI-05 | Adding two products updates the badge and cart | ✅ PASS | ✅ PASS | ✅ PASS |
| UI-06 | Removing a product from the cart empties it | ✅ PASS | ✅ PASS | ✅ PASS |
| UI-07 | Checkout with empty form shows "First Name is required" (negative) | ✅ PASS | ✅ PASS | ✅ PASS |
| UI-08 | Complete checkout shows the order confirmation | ✅ PASS | ❌ FAIL | ❌ FAIL |
| UI-09 | Every product shows its own image (visual) | ✅ PASS | ❌ FAIL | ✅ PASS |
| UI-10 | Add to cart and Remove work for every product (badge, cart page) | ✅ PASS | ✅ PASS | ✅ PASS |

A ❌ for problem_user / error_user is a bug found (those users contain bugs on purpose). A ❌ for standard_user would be a real defect or a flaky test.
