import { expect, test, type Page } from "@playwright/test";

const adminEmail = process.env.E2E_ADMIN_EMAIL;
const adminPassword = process.env.E2E_ADMIN_PASSWORD;

async function signIn(page: Page, email: string, password: string) {
  await page.goto("/sign-in");
  await page.getByLabel(/^correo$/i).fill(email);
  await page.getByLabel(/^contraseña$/i).fill(password);
  await page.getByRole("button", { name: /ingresar/i }).click();
}

async function signOut(page: Page) {
  await page.getByRole("button", { name: /cerrar sesión/i }).click();
  await expect(page).toHaveURL(/\/sign-in$/);
}

test("admin onboards an organization, its owner creates a worker, the worker reaches sales", async ({ page }) => {
  if (!adminEmail || !adminPassword) {
    throw new Error("E2E_ADMIN_EMAIL and E2E_ADMIN_PASSWORD must name an existing platform admin");
  }
  const id = Date.now().toString(36);
  const orgName = `E2E Transportes ${id}`;
  const ownerEmail = `owner-${id}@e2e.test`;
  const workerEmail = `worker-${id}@e2e.test`;
  const password = "e2e-password-123";

  await signIn(page, adminEmail, adminPassword);
  await expect(page).toHaveURL(/\/organizations$/);
  await page.getByRole("button", { name: /nueva organización/i }).click();
  await page.getByLabel(/razón social/i).fill(orgName);
  await page.getByLabel(/correo del propietario/i).fill(ownerEmail);
  await page.getByLabel(/contraseña del propietario/i).fill(password);
  await page.getByRole("button", { name: /crear organización/i }).click();
  await expect(page.getByRole("cell", { name: orgName })).toBeVisible();
  await signOut(page);

  await signIn(page, ownerEmail, password);
  await expect(page).toHaveURL(/\/today$/);
  await expect(page.getByText(orgName)).toBeVisible();

  await page.getByRole("link", { name: /^puntos de venta$/i }).click();
  await page.getByRole("button", { name: /nuevo punto de venta/i }).click();
  await page.getByLabel(/^nombre$/i).fill("Agencia E2E");
  await page.getByRole("button", { name: /crear punto de venta/i }).click();
  await expect(page.getByRole("cell", { name: "Agencia E2E" })).toBeVisible();

  await page.getByRole("link", { name: /^trabajadores$/i }).click();
  await page.getByRole("button", { name: /nuevo trabajador/i }).click();
  await page.getByLabel(/^correo$/i).fill(workerEmail);
  await page.getByLabel(/^contraseña$/i).fill(password);
  await page.getByLabel(/punto de venta/i).selectOption({ label: "Agencia E2E" });
  await page.getByLabel(/^nombres$/i).fill("Ana");
  await page.getByLabel(/^apellidos$/i).fill("Quispe");
  await page.getByLabel(/^dni$/i).fill("12345678");
  await page.getByLabel(/^teléfono$/i).fill("987654321");
  await page.getByRole("button", { name: /crear trabajador/i }).click();
  await expect(page.getByRole("status")).toContainText(workerEmail);
  await signOut(page);

  await signIn(page, workerEmail, password);
  await expect(page).toHaveURL(/\/sales$/);
  await expect(page.getByText("Agencia E2E")).toBeVisible();
  await expect(page.getByRole("link", { name: /^trabajadores$/i })).toHaveCount(0);
  await expect(page.getByRole("link", { name: /^puntos de venta$/i })).toHaveCount(0);

  await page.goto("/workers");
  await expect(page).toHaveURL(/\/sales$/);
});
