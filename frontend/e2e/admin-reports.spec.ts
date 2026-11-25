import { expect, test } from "@playwright/test";

const adminEmail = process.env.E2E_ADMIN_EMAIL;
const adminPassword = process.env.E2E_ADMIN_PASSWORD;

test("admin confirms its password to read an organization's business days", async ({ page }) => {
  if (!adminEmail || !adminPassword) {
    throw new Error("E2E_ADMIN_EMAIL and E2E_ADMIN_PASSWORD must name an existing platform admin");
  }
  const id = Date.now().toString(36);
  const orgName = `E2E Admin ${id}`;

  await page.goto("/sign-in");
  await page.getByLabel(/^correo$/i).fill(adminEmail);
  await page.getByLabel(/^contraseña$/i).fill(adminPassword);
  await page.getByRole("button", { name: /ingresar/i }).click();
  await expect(page).toHaveURL(/\/organizations$/);
  await page.getByRole("button", { name: /nueva organización/i }).click();
  await page.getByLabel(/razón social/i).fill(orgName);
  await page.getByLabel(/correo del propietario/i).fill(`owner-${id}@e2e.test`);
  await page.getByLabel(/contraseña del propietario/i).fill("e2e-password-123");
  await page.getByRole("button", { name: /crear organización/i }).click();

  // The organization's profile needs no confirmation; its sales do.
  await page.getByRole("link", { name: orgName }).click();
  await expect(page.getByLabel(/razón social/i)).toHaveValue(orgName);
  await page.getByRole("link", { name: /ventas y cierres/i }).click();
  await expect(page.getByRole("heading", { name: /confirma tu contraseña/i })).toBeVisible();
  await page.getByLabel(/^contraseña$/i).fill("not-the-password");
  await page.getByRole("button", { name: /confirmar/i }).click();
  await expect(page.getByRole("alert")).toContainText("La contraseña no es correcta.");

  await page.getByLabel(/^contraseña$/i).fill(adminPassword);
  await page.getByRole("button", { name: /confirmar/i }).click();
  await expect(page.getByRole("heading", { name: /días operativos/i })).toBeVisible();
  await expect(page.getByText("Todavía no hay días operativos.")).toBeVisible();
});
