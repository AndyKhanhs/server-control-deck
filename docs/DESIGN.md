---
version: alpha
name: Ops Console
description: Vietnamese web console for operating services and Docker containers on a single Linux server.
colors:
  primary: "#2563EB"
  primary-hover: "#1D4ED8"
  on-primary: "#FFFFFF"
  secondary: "#60A5FA"
  neutral: "#0F172A"
  surface: "#0F172A"
  surface-container: "#1E293B"
  on-surface: "#F1F5F9"
  on-surface-variant: "#94A3B8"
  outline: "#64748B"
  outline-variant: "#334155"
  selected: "#1E3A5F"
  on-selected: "#60A5FA"
  danger: "#DC2626"
  danger-hover: "#B91C1C"
  on-danger: "#FFFFFF"
  success: "#4ADE80"
  success-container: "#14352A"
  warning: "#FBBF24"
  warning-container: "#3A2E14"
  error: "#F87171"
  error-container: "#3F1D24"
  stopped: "#CBD5E1"
  stopped-container: "#334155"
  light:
    surface: "#F8FAFC"
    surface-container: "#FFFFFF"
    on-surface: "#0F172A"
    on-surface-variant: "#475569"
    outline: "#64748B"
    outline-variant: "#E2E8F0"
    link: "#1D4ED8"
    selected: "#EFF6FF"
    on-selected: "#1D4ED8"
    success: "#166534"
    success-container: "#DCFCE7"
    warning: "#92400E"
    warning-container: "#FEF3C7"
    error: "#B91C1C"
    error-container: "#FEE2E2"
    stopped: "#475569"
    stopped-container: "#F1F5F9"
typography:
  headline-lg:
    fontFamily: Inter
    fontSize: 24px
    fontWeight: 600
    lineHeight: 32px
  headline-md:
    fontFamily: Inter
    fontSize: 16px
    fontWeight: 600
    lineHeight: 24px
  body-lg:
    fontFamily: Inter
    fontSize: 16px
    fontWeight: 400
    lineHeight: 24px
  body-md:
    fontFamily: Inter
    fontSize: 14px
    fontWeight: 400
    lineHeight: 22px
  body-sm:
    fontFamily: Inter
    fontSize: 12px
    fontWeight: 400
    lineHeight: 18px
  label-md:
    fontFamily: Inter
    fontSize: 14px
    fontWeight: 500
    lineHeight: 22px
  label-sm:
    fontFamily: Inter
    fontSize: 12px
    fontWeight: 500
    lineHeight: 18px
  code-md:
    fontFamily: JetBrains Mono
    fontSize: 14px
    fontWeight: 400
    lineHeight: 22px
  code-sm:
    fontFamily: JetBrains Mono
    fontSize: 12px
    fontWeight: 400
    lineHeight: 18px
rounded:
  sm: 6px
  md: 8px
spacing:
  xs: 4px
  sm: 8px
  compact: 12px
  md: 16px
  lg: 24px
  xl: 32px
  sidebar: 240px
  mobile-header: 56px
  touch-target: 44px
motion:
  state-change:
    duration: 150ms
    delay: 0ms
    timingFunction: ease-out
  surface-enter:
    duration: 200ms
    delay: 0ms
    timingFunction: ease-out
  surface-exit:
    duration: 150ms
    delay: 0ms
    timingFunction: ease-in
components:
  button-primary:
    backgroundColor: "{colors.primary}"
    textColor: "{colors.on-primary}"
    typography: "{typography.label-md}"
    rounded: "{rounded.sm}"
    height: 32px
    padding: 16px
  button-primary-hover:
    backgroundColor: "{colors.primary-hover}"
    textColor: "{colors.on-primary}"
  button-secondary:
    backgroundColor: "{colors.surface-container}"
    textColor: "{colors.on-surface}"
    typography: "{typography.label-md}"
    rounded: "{rounded.sm}"
    height: 32px
    padding: 16px
  button-danger:
    backgroundColor: "{colors.danger}"
    textColor: "{colors.on-danger}"
    typography: "{typography.label-md}"
    rounded: "{rounded.sm}"
    height: 32px
    padding: 16px
  button-danger-hover:
    backgroundColor: "{colors.danger-hover}"
    textColor: "{colors.on-danger}"
  button-mobile:
    backgroundColor: "{colors.surface-container}"
    textColor: "{colors.on-surface}"
    typography: "{typography.label-md}"
    rounded: "{rounded.sm}"
    height: 44px
  input:
    backgroundColor: "{colors.surface-container}"
    textColor: "{colors.on-surface}"
    typography: "{typography.body-md}"
    rounded: "{rounded.sm}"
    height: 32px
    padding: 12px
  input-mobile:
    backgroundColor: "{colors.surface-container}"
    textColor: "{colors.on-surface}"
    typography: "{typography.body-lg}"
    rounded: "{rounded.sm}"
    height: 44px
  card:
    backgroundColor: "{colors.surface-container}"
    textColor: "{colors.on-surface}"
    rounded: "{rounded.md}"
    padding: 24px
  card-mobile:
    backgroundColor: "{colors.surface-container}"
    textColor: "{colors.on-surface}"
    rounded: "{rounded.md}"
    padding: 16px
  sidebar:
    backgroundColor: "{colors.surface-container}"
    textColor: "{colors.on-surface}"
    width: 240px
  nav-item-active:
    backgroundColor: "{colors.selected}"
    textColor: "{colors.on-selected}"
    typography: "{typography.label-md}"
    rounded: "{rounded.sm}"
  tag-running:
    backgroundColor: "{colors.success-container}"
    textColor: "{colors.success}"
    typography: "{typography.label-sm}"
    rounded: "{rounded.sm}"
  tag-processing:
    backgroundColor: "{colors.warning-container}"
    textColor: "{colors.warning}"
    typography: "{typography.label-sm}"
    rounded: "{rounded.sm}"
  tag-error:
    backgroundColor: "{colors.error-container}"
    textColor: "{colors.error}"
    typography: "{typography.label-sm}"
    rounded: "{rounded.sm}"
  tag-stopped:
    backgroundColor: "{colors.stopped-container}"
    textColor: "{colors.stopped}"
    typography: "{typography.label-sm}"
    rounded: "{rounded.sm}"
  code-editor:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.on-surface}"
    typography: "{typography.code-md}"
    rounded: "{rounded.md}"
    padding: 16px
  bottom-sheet:
    backgroundColor: "{colors.surface-container}"
    textColor: "{colors.on-surface}"
    rounded: "{rounded.md}"
    padding: 16px
  dialog:
    backgroundColor: "{colors.surface-container}"
    textColor: "{colors.on-surface}"
    rounded: "{rounded.md}"
    padding: 24px
---

# Ops Console

## Overview

A calm, precise and utilitarian operations console for one Linux server. Operators check the status of systemd services and Docker containers, start, stop and restart them, and safely edit service configuration. The audience is system operators on desktop and on call from a phone.

The visual language follows Ant Design: compact, structured and data-first. Metrics charts, logs and alerts live in Grafana, a separate product reached through external links. Full screen specifications are in `UI_DESIGN.md`.

## Colors

Dark theme is the default. All top-level color tokens are the dark theme. Use the `light` group only when a light screen is explicitly requested.

- **Primary (#2563EB):** solid fill for the single main action in an area, always with white text. Never use it as text on dark surfaces.
- **Secondary (#60A5FA):** links, the active navigation item and focus rings.
- **Neutral (#0F172A, #1E293B):** page background and card surfaces. Most of every screen is neutral.
- **Success, warning, error:** reserved for status. Use the tinted container color behind status text.
- **Stopped:** gray, because an operator may stop something on purpose. Red is only for real failures.
- **Danger (#DC2626):** solid red fill only for the confirm button inside a confirmation dialog.

## Typography

Inter for the interface and JetBrains Mono for configuration code, image names, IP addresses and ports. Use tabular numbers for counts and times. Keep line heights generous enough for Vietnamese diacritics. Mobile inputs use 16px text.

## Layout

- **Desktop (1024px and up, designed at 1440px):** fixed 240px left sidebar, 24px content padding, multi-column content. Page title on the left, main action on the right.
- **Mobile (from 360px):** 56px top bar with a hamburger menu that opens a left drawer. Single column, 16px padding, tables become cards, no horizontal page scrolling. Every touch target is at least 44 x 44px. Confirmations, filters and action menus open as bottom sheets. Forms, version previews and diffs open as full-screen panels.
- **Navigation:** "Tổng quan", "Dịch vụ", "Container", "Người dùng", "Nhật ký thao tác". Below a divider, "Mở Grafana" with an external-link icon and the note "Cần đăng nhập riêng". At the bottom, the username and role, which open "Tài khoản cá nhân" and "Đăng xuất".
- **Roles:** Admin sees everything. Operator does not see "Người dùng" or "Nhật ký thao tác" and reads configuration only. Viewer also has no control buttons, no configuration access and no log links. Hide actions a role cannot use.
- **Config screen:** editor takes two thirds on the left with validation results directly below it, version history takes one third on the right. On mobile these become tabs.

## Elevation & Depth

Flat surfaces separated by tone and 1px borders (`outline-variant`). Only dropdowns, toasts and dialogs cast a shadow. No gradients, glow or glass effects.

## Shapes

6px radius for buttons, inputs and tags. 8px radius for cards, tables and dialogs. Bottom sheets round only their top corners. Use simple 16px outlined icons in the Ant Design style.

## Motion & Micro-interaction

Short, functional transitions only. While an action runs, its button shows a spinner and other actions on the same object are disabled. Respect reduced motion.

## Voice & Content Strategy

- All interface text is in Vietnamese, in sentence case, short and factual, without exclamation marks.
- Fixed terms: "Khởi động", "Dừng", "Khởi động lại", "Áp dụng", "Khôi phục", "Container", "Dịch vụ", "Nhật ký thao tác".
- Status labels: "Đang chạy", "Đã dừng", "Lỗi", "Đang xử lý", "Được bảo vệ".
- Buttons name the outcome. Dialogs use "Hủy" and a specific verb.
- Errors say what failed and offer "Thử lại". Empty states explain why the list is empty.
- Dates look like `02/01/2027 15:30`. Durations look like `3 ngày 4 giờ`.

## Components

- **Buttons:** primary solid blue, secondary outlined with `outline`, solid danger only in dialogs. Row actions are secondary buttons.
- **Status tags:** tinted background, icon and text together.
- **Inputs:** label above the field, help or error text below, `outline` border.
- **Tables:** actions in the last column, no row selection checkboxes. Protected core containers show a lock tag "Được bảo vệ" instead of buttons.
- **Stat cards:** a label and one number. The whole card is a link.
- **Mobile cards:** name and status first, details below, "Khởi động lại" visible directly on the card.
- **Confirmation dialog:** title names the action and object, body states the consequence. On mobile it is a bottom sheet.
- **Bottom sheet (mobile):** attached to the bottom edge, full width, drag handle on top, dimmed page behind, at most 85% of the screen height. Full-width stacked buttons with the confirm button above and "Hủy" at the very bottom, plus safe-area padding. No text inputs inside; put them on the page or in a full-screen panel.
- **Grafana links:** always carry an external-link icon.
- **Code editor:** monospace with line numbers and restrained syntax highlighting.
- **States:** skeletons while loading, a short empty message, and an error message with a retry button.

## Do's and Don'ts

- Do keep text contrast at 4.5:1 or higher.
- Do pair every status color with text or an icon.
- Do keep the restart action one tap away on mobile container cards.
- Don't add charts, sparklines, CPU or RAM gauges, alert counts, log viewers or a notification bell.
- Don't add a server switcher, terminal, search for commands or AI assistant.
- Don't add create or delete actions for containers, bulk actions, or environment variables.
- Don't add sign up, forgot password, social login or two-factor authentication.
- Don't add edit or delete actions to the audit log.
- Don't use orange branding, gradients, illustrations or stock photos.
