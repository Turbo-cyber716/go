import { expect, test } from '@playwright/test'

test.beforeEach(async ({ page }) => {
  await page.goto('/login')
  await page.waitForFunction(() => Boolean(document.querySelector('#__nuxt')?.__vue_app__))
})

test('login stores the access token and displays the authenticated account', async ({ page }) => {
  await page.route('**/api/v1/auth/login', async (route) => {
    await route.fulfill({
      status: 200,
      contentType: 'application/json',
      body: JSON.stringify({ access_token: 'test-user-access-token' }),
    })
  })
  await page.route('**/api/v1/auth/me', async (route) => {
    await route.fulfill({
      status: 200,
      contentType: 'application/json',
      body: JSON.stringify({ id: 17, email: 'tester@example.com' }),
    })
  })

  await page.getByLabel('邮箱').fill('tester@example.com')
  await page.getByLabel('密码').fill('correct-horse-battery')
  await page.getByRole('button', { name: '登录', exact: true }).click()

  await expect(page.getByRole('heading', { name: '登录成功' })).toBeVisible()
  await expect(page.getByText('当前账号：tester@example.com')).toBeVisible()
  await expect.poll(() => page.evaluate(() => localStorage.getItem('tclrc_access_token')))
    .toBe('test-user-access-token')
})

test('login displays a useful error when the API rejects credentials', async ({ page }) => {
  await page.route('**/api/v1/auth/login', async (route) => {
    await route.fulfill({
      status: 401,
      contentType: 'application/json',
      body: JSON.stringify({ error: 'invalid_credentials' }),
    })
  })

  await page.getByLabel('邮箱').fill('tester@example.com')
  await page.getByLabel('密码').fill('incorrect-password')
  await page.getByRole('button', { name: '登录', exact: true }).click()

  await expect(page.locator('.error')).toHaveText('invalid_credentials')
  await expect(page.getByRole('heading', { name: '登录控制台' })).toBeVisible()
})

test('registration mode exposes the account creation form', async ({ page }) => {
  await page.getByRole('button', { name: '立即注册' }).click()

  await expect(page.getByRole('heading', { name: '创建账号' })).toBeVisible()
  await expect(page.getByRole('button', { name: '创建账号', exact: true })).toBeVisible()
  await expect(page.getByLabel('密码')).toHaveAttribute('minlength', '10')
})
