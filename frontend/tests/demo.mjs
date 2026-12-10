import { chromium } from "playwright";
import { expect } from "playwright/test";

const browser = await chromium.launch(process.env.CHROMIUM_PATH
  ? { executablePath: process.env.CHROMIUM_PATH } : {});
try {
  const page = await browser.newPage({ viewport: { width: 390, height: 844 } });
  await page.goto(process.env.RELAY_DEMO_URL ?? new URL("../../demo/index.html", import.meta.url).href);
  const ana = page.getByRole("list", { name: "Mensajes de Ana" });
  const bruno = page.getByRole("list", { name: "Mensajes de Bruno" });
  const draft = "No pierdas mi borrador";
  const message = "Mensaje durante el corte";
  await page.getByLabel("Mensaje de Ana").fill(draft);
  await page.getByRole("button", { name: "Simular corte de Ana" }).click();
  await expect(page.getByRole("status")).toHaveText("Sin conexión");
  await expect(page.getByRole("button", { name: "Enviar como Ana" })).toBeDisabled();
  await page.getByLabel("Mensaje de Bruno").fill(message);
  await page.getByRole("button", { name: "Enviar como Bruno" }).click();
  await expect(bruno.getByText(message)).toHaveCount(1);
  await expect(ana.getByText(message)).toHaveCount(0);
  await page.getByRole("button", { name: "Restablecer conexión" }).click();
  await expect(page.getByRole("status")).toHaveText("Conectada");
  await expect(page.getByLabel("Mensaje de Ana")).toHaveValue(draft);
  await expect(ana.getByText(message)).toHaveCount(1);
  await page.getByRole("button", { name: "Enviar como Ana" }).click();
  await expect(bruno.getByText(draft)).toHaveCount(1);
  await page.getByRole("button", { name: "Reiniciar demo" }).click();
  await expect(ana.getByRole("listitem")).toHaveCount(1);
  await expect(bruno.getByRole("listitem")).toHaveCount(1);
  if (await page.evaluate(() => document.documentElement.scrollWidth > innerWidth)) {
    throw new Error("La demo produce desplazamiento horizontal en móvil");
  }
  console.log("PASS: mobile layout, cut, missed message, recovery, draft, and reset");
} finally {
  await browser.close();
}
