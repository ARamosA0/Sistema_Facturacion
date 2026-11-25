import { expect, test, type Page } from "@playwright/test";

const adminEmail = process.env.E2E_ADMIN_EMAIL;
const adminPassword = process.env.E2E_ADMIN_PASSWORD;

async function signIn(page: Page, email: string, password: string) {
  await page.goto("/sign-in");
  await page.getByLabel(/^correo$/i).fill(email);
  await page.getByLabel(/^contraseña$/i).fill(password);
  await page.getByRole("button", { name: /ingresar/i }).click();
}

// Navigation clicks go through the main menu: pages also link to each other.
const nav = (page: Page, name: RegExp) => page.getByRole("navigation", { name: "Principal" }).getByRole("link", { name });

async function signOut(page: Page) {
  await page.getByRole("button", { name: /cerrar sesión/i }).click();
  await expect(page).toHaveURL(/\/sign-in$/);
}

// Needs the whole Compose stack, including the worker that generates the PDF.
test("worker sells remaining capacity then closes a cash session", async ({ page }) => {
  if (!adminEmail || !adminPassword) {
    throw new Error("E2E_ADMIN_EMAIL and E2E_ADMIN_PASSWORD must name an existing platform admin");
  }
  const id = Date.now().toString(36);
  const ownerEmail = `owner-${id}@e2e.test`;
  const workerEmail = `worker-${id}@e2e.test`;
  const password = "e2e-password-123";
  const destination = `Ica ${id}`;

  await signIn(page, adminEmail, adminPassword);
  await page.getByRole("button", { name: /nueva organización/i }).click();
  await page.getByLabel(/razón social/i).fill(`E2E Caja ${id}`);
  await page.getByLabel(/correo del propietario/i).fill(ownerEmail);
  await page.getByLabel(/contraseña del propietario/i).fill(password);
  await page.getByRole("button", { name: /crear organización/i }).click();
  await expect(page.getByRole("cell", { name: `E2E Caja ${id}` })).toBeVisible();
  await signOut(page);

  // The owner sets up an agency, its worker and a departure with two seats.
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
  await page.getByLabel(/^destino$/i).fill(destination);
  await page.getByRole("button", { name: /crear ruta/i }).click();
  await expect(page.getByRole("cell", { name: destination })).toBeVisible();
  await nav(page, /^salidas$/i).click();
  await page.getByRole("button", { name: /nueva salida/i }).click();
  await page.getByLabel(/^ruta$/i).selectOption({ label: `Lima → ${destination}` });
  await page.getByLabel(/fecha y hora de salida/i).fill(`${new Date().getFullYear() + 1}-06-15T10:00`);
  await page.getByLabel(/tarifa/i).fill("45");
  await page.getByLabel(/capacidad/i).fill("2");
  await page.getByRole("button", { name: /programar salida/i }).click();
  await expect(page.getByRole("cell", { name: "S/ 45.00" })).toBeVisible();
  await signOut(page);

  // The worker opens the business day and the register, then sells both seats.
  await signIn(page, workerEmail, password);
  await nav(page, /^caja$/i).click();
  await page.getByRole("button", { name: /abrir día/i }).click();
  await page.getByLabel(/monto inicial/i).fill("50");
  await page.getByRole("button", { name: /abrir caja/i }).click();
  await expect(page.getByRole("heading", { name: /caja abierta/i })).toBeVisible();

  await nav(page, /^vender$/i).click();
  const departure = page.locator("label", { hasText: `Lima → ${destination}` });
  await expect(departure).toContainText("2 disponibles");
  await departure.getByRole("radio").check();
  await page.getByLabel(/pasajeros/i).fill("2");
  await expect(page.getByText("S/ 90.00")).toBeVisible();
  await page.getByRole("button", { name: /confirmar venta/i }).click();
  await expect(page.getByRole("status")).toContainText("S/ 90.00");
  // Availability comes from the server: the departure is now sold out.
  await expect(departure).toContainText("0 disponibles");
  await expect(departure.getByRole("radio")).toBeDisabled();

  // Closing with S/ 135 counted against S/ 140 expected shows the shortage and the PDF.
  await nav(page, /^caja$/i).click();
  await page.getByLabel(/efectivo contado/i).fill("135");
  await page.getByLabel(/^contraseña$/i).fill(password);
  await page.getByRole("button", { name: /cerrar caja/i }).click();
  const summary = page.getByRole("region", { name: /cierre de caja/i });
  await expect(summary).toContainText("Efectivo esperado: S/ 140.00");
  await expect(summary).toContainText("-S/ 5.00 (faltante)");
  const pdfLink = summary.getByRole("link", { name: /descargar cierre/i });
  await expect(pdfLink).toBeVisible({ timeout: 20_000 });
  const pdf = await page.request.get((await pdfLink.getAttribute("href"))!);
  expect(pdf.status()).toBe(200);
  expect(pdf.headers()["content-type"]).toBe("application/pdf");
  expect((await pdf.body()).subarray(0, 5).toString()).toBe("%PDF-");

  // With every register closed, the Z closes the day and has its own PDF.
  await page.getByLabel(/^contraseña$/i).fill(password);
  await page.getByRole("button", { name: /cierre z/i }).click();
  const z = page.getByRole("region", { name: /cierre z/i });
  await expect(z).toContainText("-S/ 5.00 (faltante)");
  const zLink = z.getByRole("link", { name: /descargar reporte z/i });
  await expect(zLink).toBeVisible({ timeout: 20_000 });
  const zPdf = await page.request.get((await zLink.getAttribute("href"))!);
  expect(zPdf.status()).toBe(200);
  expect(zPdf.headers()["content-type"]).toBe("application/pdf");
  expect((await zPdf.body()).subarray(0, 5).toString()).toBe("%PDF-");
  await signOut(page);

  // The owner sees the sale in the organization's daily report.
  await signIn(page, ownerEmail, password);
  await nav(page, /^reporte diario$/i).click();
  await expect(page.getByRole("cell", { name: `Lima → ${destination}` })).toBeVisible({ timeout: 20_000 });
  await expect(page.getByRole("row", { name: /totales/i })).toContainText("S/ 90.00");
});
