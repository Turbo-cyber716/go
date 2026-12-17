import { expect, test } from '@playwright/test'

const device = {
  id: 41,
  device_uuid: 'windows-simulator-device-0001',
  device_name: 'Windows 测试电视',
  manufacturer: 'Microsoft',
  model: 'Windows Simulator',
  android_version: '测试环境',
  app_version: '0.1.0',
  status: 'online',
}

test.beforeEach(async ({ page }) => {
  await page.addInitScript(() => {
    localStorage.setItem('tclrc_access_token', 'test-user-access-token')
  })
})

test('device pairing submits the six-digit code and refreshes the device list', async ({ page }) => {
  let paired = false

  await page.route('**/api/v1/devices', async (route) => {
    await route.fulfill({
      status: 200,
      contentType: 'application/json',
      body: JSON.stringify({ items: paired ? [device] : [] }),
    })
  })
  await page.route('**/api/v1/devices/pair', async (route) => {
    expect(route.request().method()).toBe('POST')
    expect(route.request().headers()['authorization']).toBe('Bearer test-user-access-token')
    expect(route.request().postDataJSON()).toEqual({ code: '123456' })
    paired = true
    await route.fulfill({
      status: 200,
      contentType: 'application/json',
      body: JSON.stringify({ device_id: device.id, paired: true }),
    })
  })

  await page.goto('/devices')

  await expect(page.getByText('还没有绑定电视。')).toBeVisible()
  await page.getByPlaceholder('输入 6 位配对码').fill('123456')
  await page.getByRole('button', { name: '绑定设备' }).click()

  await expect(page.getByText('绑定成功。')).toBeVisible()
  await expect(page.getByRole('button', { name: 'Windows 测试电视' })).toBeVisible()
})

test('remote controls stay locked until TV approval and stop after the session ends', async ({ page }) => {
  let sessionStatus = 'none'
  const commands: string[] = []

  await page.route('**/api/v1/devices', async (route) => {
    await route.fulfill({
      status: 200,
      contentType: 'application/json',
      body: JSON.stringify({ items: [device] }),
    })
  })
  await page.route('**/api/v1/devices/41/session', async (route) => {
    await route.fulfill({
      status: 200,
      contentType: 'application/json',
      body: JSON.stringify({
        session: sessionStatus === 'none' ? null : { id: 'session-test-41', status: sessionStatus },
      }),
    })
  })
  await page.route('**/api/v1/devices/41/sessions', async (route) => {
    expect(route.request().method()).toBe('POST')
    sessionStatus = 'requested'
    await route.fulfill({
      status: 201,
      contentType: 'application/json',
      body: JSON.stringify({ session_id: 'session-test-41', status: 'requested' }),
    })
  })
  await page.route('**/api/v1/devices/41/commands', async (route) => {
    commands.push(route.request().postDataJSON().command)
    await route.fulfill({
      status: 200,
      contentType: 'application/json',
      body: JSON.stringify({ command_id: 'command-test-1', status: 'simulated' }),
    })
  })
  await page.route('**/api/v1/sessions/session-test-41/end', async (route) => {
    sessionStatus = 'ended'
    await route.fulfill({
      status: 200,
      contentType: 'application/json',
      body: JSON.stringify({ ended: true }),
    })
  })

  await page.goto('/devices')
  await page.getByRole('button', { name: '请求电视授权' }).click()
  await expect(page.getByText('等待电视授权')).toBeVisible()
  await expect(page.getByRole('button', { name: '上' })).toBeDisabled()

  sessionStatus = 'active'
  await expect(page.getByText('控制中')).toBeVisible({ timeout: 5000 })
  await expect(page.getByRole('button', { name: '上' })).toBeEnabled()
  await page.getByRole('button', { name: '上' }).click()

  await expect.poll(() => commands).toEqual(['up'])
  await expect(page.getByText(/Windows 模拟器已接收/).first()).toBeVisible()

  await page.getByRole('button', { name: '结束控制' }).click()
  await expect(page.getByText('已结束', { exact: true })).toBeVisible()
  await expect(page.getByRole('button', { name: '上' })).toBeDisabled()
  expect(commands).toEqual(['up'])
})
