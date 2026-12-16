# UI Test Cases – SauceDemo (https://www.saucedemo.com)

Password for all users: `secret_sauce`. Automated with Playwright (`ui-tests/tests/shop.spec.ts`); every case is run as **standard_user**, **problem_user** and **error_user**.
Pass/fail matrix for all three users: [`evidence/reports/ui-results.md`](../evidence/reports/ui-results.md).

**Required set (6):** UI-01 (login), UI-04 (sorting), UI-05 + UI-06 (cart), UI-07 + UI-08 (checkout). **Negative tests: UI-02, UI-03, UI-07** (3 required, 3 delivered). UI-09 (images) and UI-10 (Add/Remove on every product) are extra checks.

| ID | Title | Type | Preconditions | Steps | Test data | Expected result |
|---|---|---|---|---|---|---|
| UI-01 | Valid login opens products page | Positive | Browser on `/` | 1. Enter username 2. Enter password 3. Click Login | `<user>` / `secret_sauce` | URL contains `inventory.html`; 6 products shown |
| UI-02 | Wrong password rejected | **Negative** | Browser on `/` | 1. Enter valid username 2. Enter wrong password 3. Click Login | `<user>` / `wrong_password` | Error "Username and password do not match…"; products page NOT opened |
| UI-03 | Empty username rejected | **Negative** | Browser on `/` | 1. Leave both fields empty 2. Click Login | – | Error "Username is required" |
| UI-04 | Sort by price low → high | Positive | Logged in | 1. Choose "Price (low to high)" in the sort dropdown 2. Read all prices | – | Prices in ascending order; no error popup |
| UI-05 | Add two products to cart | Positive | Logged in | 1. Add Backpack 2. Add Bike Light 3. Open cart | Backpack, Bike Light | Cart badge = 2; cart lists 2 items |
| UI-06 | Remove product from cart | Positive | Logged in | 1. Add Backpack 2. Open cart 3. Click Remove | Backpack | Cart becomes empty |
| UI-07 | Checkout with empty form | **Negative** | Item in cart, on checkout form | 1. Click Continue without typing | – | Error "First Name is required" |
| UI-08 | Complete checkout | Positive | Item in cart, on checkout form | 1. Type first name, last name, postal code 2. Continue 3. Finish | Test / User / 673101 | Fields keep typed text; overview page opens; "Thank you for your order" shown |
| UI-09 | Product images are distinct (extra) | Visual | Logged in | 1. Look at the 6 product images | – | 6 different images |
| UI-10 | Add and Remove work for every product (extra) | Positive | Logged in | 1. For each of the 6 products click Add, check it shows Remove 2. Click Remove, check it shows Add to cart | all 6 products | Button toggles correctly for every product; cart badge empty at the end |

## How to run
```bash
cd ui-tests
npm install && npx playwright install chromium
npm run test:all          # runs all 3 users + builds evidence/reports/ui-results.md
npm run report:problem    # opens the Playwright HTML report (also :standard / :error)
```
