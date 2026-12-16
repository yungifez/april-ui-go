import { test, expect } from '@playwright/test';

test('serves embedded assets and operates the Alpine dialog', async ({ page }) => {
    const errors = [];
    page.on('pageerror', error => errors.push(error.message));
    await page.goto('/');
    await expect(page.getByRole('button', { name: 'Disabled', exact: true })).toBeDisabled();
    const trigger = page.getByRole('button', { name: 'Open dialog', exact: true });
    const dialog = page.getByRole('dialog');
    await expect(dialog).toBeHidden();
    await trigger.click();
    await expect(dialog).toBeVisible();
    await expect(dialog).toHaveAccessibleName('Edit profile');
    await expect(dialog).toHaveAccessibleDescription('A dialog rendered by Laravel Go.');
    await page.getByLabel('Display name').fill("Go");
    await page.keyboard.press('Escape');
    await expect(dialog).toBeHidden();
    await expect(trigger).toBeFocused();
    await trigger.click();
    await dialog.getByRole('button', { name: 'Close', exact: true }).click();
    await expect(dialog).toBeHidden();
    await trigger.click();
    await page.locator('[data-slot="dialog-overlay"]').click({ position: { x: 5, y: 5 } });
    await expect(dialog).toBeHidden();
    const css = await page.request.get('/vendor/april/april.css');
    expect(css.ok()).toBeTruthy();
    expect(await css.text()).toContain('--color-primary');
    expect(errors).toEqual([]);
});
