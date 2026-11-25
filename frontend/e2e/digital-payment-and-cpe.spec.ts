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

// Needs the Compose development stack: its simulated providers (INTEGRATIONS_FAKE)
// and the worker, which issues the document.
test("a Yape/Plin sale is confirmed by its payment and its boleta is issued", async ({ page }) => {
  test.setTimeout(120_000);
  if (!adminEmail || !adminPassword) {
    throw new Error("E2E_ADMIN_EMAIL and E2E_ADMIN_PASSWORD must name an existing platform admin");
  }
  const id = Date.now().toString(36);
  const ownerEmail = `owner-${id}@e2e.test`;
  const workerEmail = `worker-${id}@e2e.test`;
  const password = "e2e-password-123";

  await signIn(page, adminEmail, adminPassword);
  await page.getByRole("button", { name: /nueva organización/i }).click();
  await page.getByLabel(/razón social/i).fill(`E2E Cobro ${id}`);
  await page.getByLabel(/correo del propietario/i).fill(ownerEmail);
  await page.getByLabel(/contraseña del propietario/i).fill(password);
  await page.getByRole("button", { name: /crear organización/i }).click();
  await expect(page.getByRole("cell", { name: `E2E Cobro ${id}` })).toBeVisible();
  await signOut(page);

  // The owner: an agency, its worker, a departure and the integrations.
  await signIn(page, ownerEmail, password);
  await nav(page, /^puntos de venta$/i).click();
  await page.getByRole("button", { name: /nuevo punto de venta/i }).click();
  await page.getByLabel(/^nombre$/i).fill("Agencia E2E");
  await page.getByRole("button", { name: /crear punto de venta/i }).click();
  await expect(page.getByRole("cell", { name: "Agencia E2E" })).toBeVisible();
  await nav(page, /^trabajadores$/i).click();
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
  await nav(page, /^rutas$/i).click();
  await page.getByRole("button", { name: /nueva ruta/i }).click();
  await page.getByLabel(/^origen$/i).fill("Lima");
  await page.getByLabel(/^destino$/i).fill(`Pisco ${id}`);
  await page.getByRole("button", { name: /crear ruta/i }).click();
  await nav(page, /^salidas$/i).click();
  await page.getByRole("button", { name: /nueva salida/i }).click();
  await page.getByLabel(/^ruta$/i).selectOption({ label: `Lima → Pisco ${id}` });
  await page.getByLabel(/fecha y hora de salida/i).fill(`${new Date().getFullYear() + 1}-06-15T10:00`);
  await page.getByLabel(/tarifa/i).fill("45");
  await page.getByLabel(/capacidad/i).fill("10");
  await page.getByRole("button", { name: /programar salida/i }).click();
  await expect(page.getByRole("cell", { name: "S/ 45.00" })).toBeVisible();

  await nav(page, /^integraciones$/i).click();
  await page.getByRole("checkbox", { name: /emitir comprobantes en las ventas/i }).check();
  await page.getByRole("button", { name: /agregar emisor/i }).click();
  await page.getByLabel(/credenciales/i).fill('{"api_key":"e2e"}');
  await page.getByRole("button", { name: /guardar emisor/i }).click();
  await expect(page.getByRole("row", { name: /fakesunat/i })).toBeVisible();
  await page.getByRole("button", { name: /configurar cuenta/i }).click();
  await page.getByLabel(/credenciales/i).fill('{"signing_key":"whsec_e2e_signing_key"}');
  await page.getByRole("button", { name: /guardar cuenta/i }).click();
  await expect(page.getByRole("row", { name: /fakepay/i })).toBeVisible();
  await expect(page.getByText(/whsec_e2e/)).toHaveCount(0);
  await signOut(page);

  // The worker sells with Yape/Plin and a boleta; following the link is the provider's callback.
  await signIn(page, workerEmail, password);
  await nav(page, /^caja$/i).click();
  await page.getByRole("button", { name: /abrir día/i }).click();
  await page.getByLabel(/monto inicial/i).fill("50");
  await page.getByRole("button", { name: /abrir caja/i }).click();
  await nav(page, /^vender$/i).click();
  await page.locator("label", { hasText: `Lima → Pisco ${id}` }).getByRole("radio").check();
  await page.getByRole("radio", { name: /^yape\/plin$/i }).check();
  await page.getByLabel(/^dni del pasajero$/i).fill("87654321");
  await page.getByRole("button", { name: /confirmar venta/i }).click();

  const charge = page.getByRole("region", { name: /cobro yape\/plin/i });
  const popup = page.waitForEvent("popup");
  await charge.getByRole("link", { name: /abrir enlace de pago/i }).click();
  await expect((await popup).getByText(/pago simulado aceptado/i)).toBeVisible();

  const ticket = page.getByRole("status");
  await expect(ticket).toContainText(/venta registrada/i, { timeout: 10_000 });
  await expect(ticket).toContainText("S/ 45.00");
  // The worker issues documents every 30 seconds.
  await expect(ticket).toContainText(/B001-00000001 · emitido/, { timeout: 60_000 });
});
