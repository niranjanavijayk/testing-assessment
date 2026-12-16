import { test, expect, Page } from '@playwright/test';
import * as fs from 'fs';
import * as path from 'path';

const USER = process.env.SAUCE_USER || 'standard_user';
const PASSWORD = 'secret_sauce';
const SHOT_DIR = path.join(__dirname, '..', '..', 'evidence', 'ui-auto', USER);

async function login(page: Page, user = USER, pass = PASSWORD) {
  await page.goto('/');
  await page.locator('[data-test="username"]').fill(user);
  await page.locator('[data-test="password"]').fill(pass);
  await page.locator('[data-test="login-button"]').click();
}

async function addToCart(page: Page, slug: string) {
  await page.locator(`[data-test="add-to-cart-${slug}"]`).click();
}

async function goToCheckoutForm(page: Page) {
  await login(page);
  await addToCart(page, 'sauce-labs-backpack');
  await page.locator('.shopping_cart_link').click();
  await page.locator('[data-test="checkout"]').click();
}

// Every test saves a screenshot named <ID>-<passed|failed>.png  -> evidence/ui-auto/<user>/
test.afterEach(async ({ page }, info) => {
  const id = info.title.match(/UI-\d+/)?.[0] ?? 'test';
  fs.mkdirSync(SHOT_DIR, { recursive: true });
  await page.screenshot({ path: path.join(SHOT_DIR, `${id}-${info.status}.png`), fullPage: true });
});

test.describe(`[${USER}] SauceDemo UI tests`, () => {
  // ---------- LOGIN ----------
  test('UI-01 Valid login opens the products page', async ({ page }) => {
    await login(page);
    await expect(page).toHaveURL(/inventory\.html/);
    await expect(page.locator('.inventory_item')).toHaveCount(6);
  });

  test('UI-02 Wrong password shows an error and stays on login (negative)', async ({ page }) => {
    await login(page, USER, 'wrong_password');
    await expect(page.locator('[data-test="error"]')).toContainText('Username and password do not match');
    await expect(page).not.toHaveURL(/inventory\.html/);
  });

  test('UI-03 Empty username shows "Username is required" (negative)', async ({ page }) => {
    await page.goto('/');
    await page.locator('[data-test="login-button"]').click();
    await expect(page.locator('[data-test="error"]')).toContainText('Username is required');
  });

  // ---------- SORTING ----------
  test('UI-04 Sort by price low to high orders products correctly', async ({ page }) => {
    const dialogs: string[] = [];
    page.on('dialog', async (d) => { dialogs.push(d.message()); await d.dismiss(); });
    await login(page);
    await page.locator('[data-test="product-sort-container"]').selectOption('lohi');
    const prices = (await page.locator('.inventory_item_price').allTextContents())
      .map((t) => parseFloat(t.replace('$', '')));
    expect(dialogs, 'no error popup should appear while sorting').toEqual([]);
    expect(prices).toEqual([...prices].sort((a, b) => a - b));
  });

  // ---------- CART ----------
  test('UI-05 Adding two products updates the badge and cart', async ({ page }) => {
    await login(page);
    await addToCart(page, 'sauce-labs-backpack');
    await addToCart(page, 'sauce-labs-bike-light');
    await expect(page.locator('.shopping_cart_badge')).toHaveText('2');
    await page.locator('.shopping_cart_link').click();
    await expect(page.locator('.cart_item')).toHaveCount(2);
  });

  test('UI-06 Removing a product from the cart empties it', async ({ page }) => {
    await login(page);
    await addToCart(page, 'sauce-labs-backpack');
    await page.locator('.shopping_cart_link').click();
    await expect(page.locator('.cart_item')).toHaveCount(1);
    await page.locator('[data-test="remove-sauce-labs-backpack"]').click();
    await expect(page.locator('.cart_item')).toHaveCount(0);
  });

  // ---------- CHECKOUT ----------
  test('UI-07 Checkout with empty form shows "First Name is required" (negative)', async ({ page }) => {
    await goToCheckoutForm(page);
    await page.locator('[data-test="continue"]').click();
    await expect(page.locator('[data-test="error"]')).toContainText('First Name is required');
  });

  test('UI-08 Complete checkout shows the order confirmation', async ({ page }) => {
    await goToCheckoutForm(page);
    await page.locator('[data-test="firstName"]').fill('Test');
    await page.locator('[data-test="lastName"]').fill('User');
    await page.locator('[data-test="postalCode"]').fill('673101');
    await expect(page.locator('[data-test="firstName"]')).toHaveValue('Test');
    await expect(page.locator('[data-test="lastName"]'), 'last name field must keep what was typed').toHaveValue('User');
    await page.locator('[data-test="continue"]').click();
    await expect(page).toHaveURL(/checkout-step-two\.html/);
    await page.locator('[data-test="finish"]').click();
    await expect(page.locator('[data-test="complete-header"]')).toContainText('Thank you for your order');
  });

  // ---------- VISUAL (extra) ----------
  test('UI-09 Every product shows its own image (visual)', async ({ page }) => {
    await login(page);
    const srcs = await page.locator('.inventory_item_img img').evaluateAll(
      (imgs) => imgs.map((i) => (i as HTMLImageElement).getAttribute('src')));
    expect(new Set(srcs).size, 'all 6 products should have different images').toBe(6);
  });

  test('UI-10 Add to cart and Remove work for every product (badge, cart page)', async ({ page }) => {
    test.setTimeout(120_000);
    await login(page);
    const items = page.locator('.inventory_item');
    const n = await items.count();
    // add every product from the products page
    for (let i = 0; i < n; i++) {
      const item = items.nth(i);
      const name = ((await item.locator('.inventory_item_name').textContent()) ?? `item ${i}`).trim();
      const btn = item.locator('button');
      await btn.click();
      await expect.soft(btn, `${name}: button should change to "Remove" after Add`).toHaveText('Remove', { timeout: 2000 });
      await expect.soft(page.locator('.shopping_cart_badge'), `${name}: cart badge should be ${i + 1} after adding`).toHaveText(String(i + 1), { timeout: 2000 });
    }
    // cart page must list all of them
    await page.locator('.shopping_cart_link').click();
    await expect.soft(page.locator('.cart_item'), `cart page should list all ${n} products`).toHaveCount(n, { timeout: 2000 });
    // remove them one by one inside the cart
    for (let i = 0; i < n; i++) {
      const cartItems = page.locator('.cart_item');
      const before = await cartItems.count();
      if (before === 0) break;
      const name = ((await cartItems.first().locator('.inventory_item_name').textContent()) ?? '').trim();
      await cartItems.first().locator('button').click();
      await expect.soft(cartItems, `${name}: item should disappear from the cart after Remove`).toHaveCount(before - 1, { timeout: 2000 });
    }
    await expect(page.locator('.cart_item'), 'cart should be empty at the end').toHaveCount(0);
  });
});