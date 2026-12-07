// Browser-Teil der Demo: Übersicht öffnen, Präsentation starten, durchklicken.
async page => {
  const out = 'FRAMES_DIR'; // demo.sh setzt den Pfad ein
  await page.setViewportSize({ width: 1100, height: 600 });
  await page.goto('http://localhost:8080/');
  await page.screenshot({ path: `${out}/1.png` });
  await page.getByText('My First Talk').click();
  await page.waitForTimeout(1500);
  await page.screenshot({ path: `${out}/2.png` });
  for (const n of [3, 4]) {
    await page.keyboard.press('ArrowRight');
    await page.waitForTimeout(1200);
    await page.screenshot({ path: `${out}/${n}.png` });
  }
}
