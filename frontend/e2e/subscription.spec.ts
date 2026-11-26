import { expect, test, type Page } from "@playwright/test";

const adminEmail = process.env.E2E_ADMIN_EMAIL;
const adminPassword = process.env.E2E_ADMIN_PASSWORD;

async function signIn(page: Page, email: string, password: string) {
  await page.goto("/sign-in");
  await page.getByLabel(/^correo$/i).fill(email);
  await page.getByLabel(/^contraseña$/i).fill(password);
  await page.getByRole("button", { name: /ingresar/i }).click();
}

const nav = (page: Page, name: RegExp) => page.getByRole("navigation", { name: "Principal" }).getByRole("link", { name });

async function signOut(page: Page) {
  await page.getByRole("button", { name: /cerrar sesión/i }).click();
  await expect(page).toHaveURL(/\/sign-in$/);
}

// Needs the Compose development stack: its simulated subscription gateway (INTEGRATIONS_FAKE).
test("an organization on trial chooses a plan and stores its payment method", async ({ page }) => {
  test.setTimeout(90_000);
  if (!adminEmail || !adminPassword) {
    throw new Error("E2E_ADMIN_EMAIL and E2E_ADMIN_PASSWORD must name an existing platform admin");
  }
  const id = Date.now().toString(36);
  const planName = `Básico ${id}`;
  const ownerEmail = `owner-${id}@e2e.test`;
  const password = "e2e-password-123";

  // The admin: a plan and an organization.
  await signIn(page, adminEmail, adminPassword);
  await nav(page, /^planes$/i).click();
  await page.getByRole("button", { name: /nuevo plan/i }).click();
  await page.getByLabel(/^nombre$/i).fill(planName);
  await page.getByLabel(/precio mensual/i).fill("99.90");
  await page.getByLabel(/máximo de puntos de venta/i).fill("3");
  await page.getByRole("button", { name: /crear plan/i }).click();
  await expect(page.getByRole("row", { name: new RegExp(planName) })).toContainText("S/ 99.90");
  await nav(page, /^organizaciones$/i).click();
  await page.getByRole("button", { name: /nueva organización/i }).click();
  await page.getByLabel(/razón social/i).fill(`E2E Plan ${id}`);
  await page.getByLabel(/correo del propietario/i).fill(ownerEmail);
  await page.getByLabel(/contraseña del propietario/i).fill(password);
  await page.getByRole("button", { name: /crear organización/i }).click();
  await expect(page.getByRole("cell", { name: `E2E Plan ${id}` })).toBeVisible();
  await signOut(page);

  // The owner: its trial, the plan and the payment method through the gateway.
  await signIn(page, ownerEmail, password);
  await nav(page, /^suscripción$/i).click();
  await expect(page.getByText(/prueba gratis hasta/i)).toBeVisible();
  await page.getByRole("radio", { name: new RegExp(planName) }).check();
  await page.getByRole("button", { name: /elegir plan/i }).click();
  await expect(page.getByText(new RegExp(`tu plan: ${planName}`, "i"))).toBeVisible();
  await page.getByRole("button", { name: /registrar medio de pago/i }).click();
  await page.getByRole("link", { name: /continuar en la página de pago/i }).click();
  await expect(page).toHaveURL(/\/subscription$/);
  await expect(page.getByText(/registrado: las renovaciones se cobran a él/i)).toBeVisible();
  await signOut(page);

  // Leave the catalog as it was: the plan is retired (the organization keeps it).
  await signIn(page, adminEmail, adminPassword);
  await nav(page, /^planes$/i).click();
  const row = page.getByRole("row", { name: new RegExp(planName) });
  await row.getByRole("button", { name: /retirar/i }).click();
  await expect(row).toContainText("Retirado");
});
