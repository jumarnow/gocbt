# Design System Specification: YUME CBT Student Portal

Extracted and refined from the attached student dashboard reference (`1024×688`) for in-place redesign of `StudentLayout.jsx` and `pages/student/DashboardPage.jsx`.

## Direction & Dials
- **Surface Mode:** Operate (student exam hub: calm, unambiguous hierarchy, zero decorative clutter).
- **Design Read:** *Student exam portal dashboard in an institutional navy, cobalt, and warm-amber academic palette on a light neutral canvas, dial **ENERGY 2 / RHYTHM 2 / MOTION 1**.*
- **Identity Motif:** Full-width navy institution header (`#1E2A5E`) paired with a single cobalt active-exam focal banner (`#1D4ED8`) and crisp `1px`-bordered white operational cards (`rounded-2xl`) with internal header hairline dividers.

## Design Tokens (`:root`)

```css
:root {
  /* Brand & Surface Palette */
  --ref-topbar-bg: #1E2A5E;
  --ref-topbar-fg: #FFFFFF;
  --ref-topbar-muted: #DBEAFE;
  --ref-topbar-border: rgba(255, 255, 255, 0.28);

  --ref-canvas-bg: #F8FAFC;
  --ref-card-bg: #FFFFFF;
  --ref-card-border: #E2E8F0;

  /* Active Exam Hero Banner */
  --ref-hero-bg: #1D4ED8;
  --ref-hero-fg: #FFFFFF;
  --ref-hero-muted: #DBEAFE;

  /* Primary Exam CTA (Warm Amber) */
  --ref-cta-amber-bg: #FBBF24;
  --ref-cta-amber-hover: #F59E0B;
  --ref-cta-amber-fg: #0F172A;

  /* Text & Neutral Pills */
  --ref-text-primary: #0F172A;
  --ref-text-secondary: #475569;
  --ref-pill-neutral-bg: #F1F5F9;
  --ref-pill-neutral-fg: #334155;

  /* Typography & Radii */
  --ref-font-sans: 'Inter', ui-sans-serif, system-ui, sans-serif;
  --ref-radius-card: 16px;
  --ref-radius-button: 10px;
  --ref-radius-pill: 9999px;
}
```

## Contrast Verification (WCAG AA)
- Topbar title `#FFFFFF` on `#1E2A5E`: `13.57:1` (PASS)
- Topbar NISN `#DBEAFE` on `#1E2A5E`: `11.12:1` (PASS)
- Hero title `#FFFFFF` on `#1D4ED8`: `6.70:1` (PASS)
- Hero subtitle `#DBEAFE` on `#1D4ED8`: `5.49:1` (PASS)
- Amber CTA `#0F172A` on `#FBBF24`: `10.69:1` (PASS)
- Amber CTA hover `#0F172A` on `#F59E0B`: `9.05:1` (PASS, verified >= 4.5:1)
- Card heading `#0F172A` on `#FFFFFF`: `17.85:1` (PASS)
- Secondary metadata `#475569` on `#FFFFFF`: `7.58:1` (PASS)
- Status pill `#334155` on `#F1F5F9`: >= `9.0:1` (PASS)

## Layout & Component Structure
1. **Top Navigation Bar (`StudentLayout.jsx`):**
   - Replaces the 260px left sidebar on student screens (`DashboardPage` and `ExamResultPage`) with a single full-width navy bar (`min-h-[64px]`, `bg-[var(--color-sidebar)]`).
   - Left: compact school logo container + `appName`.
   - Right: student `name` + `NISN` (`tabular-nums`) and `Keluar` button (`min-h-[44px]`).
2. **Greeting Header:**
   - Single `<h1>` summarizing open/in-progress exam count with student's first name (`Halo, <Nama>. Ada <N> ujian yang bisa dikerjakan.`).
   - Current date formatted in `id-ID` directly below (`Rabu, 16 Desember 2026`).
3. **Hero Active Exam Banner:**
   - Displayed for exams that are currently open (`isWindowOpen`) or in progress (`isInProgress`) and not blocked/ended.
   - Cobalt surface (`#1D4ED8`, `rounded-2xl`) with status label (`Sedang berlangsung` / `Sedang dikerjakan`), exam title, real `questions_count` + `duration` + closing time metadata, and amber CTA (`Mulai ujian` / `Lanjutkan ujian`).
   - Blocked exams surface an explicit danger/warning callout above the schedule grid.
4. **Two-Column Operational Grid (`lg:grid-cols-12`, `8 + 4` split on desktop, single column on mobile/tablet):**
   - Left (`lg:col-span-8`): `Jadwal berikutnya` card (upcoming sessions with date, time, duration, relative day label) stacked above `Riwayat ujian` card (completed/expired sessions with date range, duration, score/result link, or `Sesi berakhir` pill).
   - Right (`lg:col-span-4`): `Sebelum mulai` card containing 4 concise exam-readiness reminders.
5. **Resilience States:**
   - Loading: structured skeleton blocks matching the greeting, hero banner, and two-column cards.
   - Error: clear alert card with retry button (`refetch`).
   - Empty: calm unified empty card when no exams are assigned.
