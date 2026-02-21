# ttui - Development Plan

## Phase 1: Foundation (Current)
- [x] Follow Go best practices (move entry point to `cmd/ttui/main.go`)
- [x] Create project structure
- [x] Securely store Telegram API credentials (`.env`)
- [x] Initialize Go module and dependencies (`gotd`, `bubbletea`)
- [x] Basic MTProto connection test

## Phase 2: Authentication & Session
- [x] Implement File-based Session Storage (avoid re-logins)
- [x] Create Interactive Login Flow:
    - [x] Phone number input
    - [x] SMS/Telegram code input
    - [x] 2FA Password support (if enabled)
- [x] `self` command to verify identity

## Phase 3: Core TUI (The Messenger)
- [x] Initialize Bubble Tea `Model` and `Update` loop
- [x] **Sidebar:** Fetch and display Chat/Dialog list (Responsive & Themed)
- [x] **Navigation:** Sidebar scrolling and selection
- [ ] **Main View:** Fetch and display Message History for selected chat
- [ ] **Input:** Basic text message sending
- [ ] Real-time updates (handling incoming MTProto events)

## Phase 4: Refinement & UX
- [ ] Basic message formatting (Colors for names, timestamps)
- [ ] Support for non-text messages (display `[PHOTO]`, `[VOICE]`, etc.)
- [ ] Scrollback support in history
- [ ] Chat switching shortcuts

## Phase 5: "Zulfikar" Special Features
- [ ] Open external links/media via `xdg-open` or `open`
- [ ] Single binary compilation optimization
- [ ] Optional: Markdown-style text formatting support
