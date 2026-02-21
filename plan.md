# ttui - Development Plan

## Phase 1: Foundation (Current)
- [x] Create project structure
- [x] Securely store Telegram API credentials (`.env`)
- [x] Initialize Go module and dependencies (`gotd`, `bubbletea`)
- [x] Basic MTProto connection test

## Phase 2: Authentication & Session
- [ ] Implement File-based Session Storage (avoid re-logins)
- [ ] Create Interactive Login Flow:
    - [ ] Phone number input
    - [ ] SMS/Telegram code input
    - [ ] 2FA Password support (if enabled)
- [ ] `self` command to verify identity

## Phase 3: Core TUI (The Messenger)
- [ ] Initialize Bubble Tea `Model` and `Update` loop
- [ ] **Sidebar:** Fetch and display Chat/Dialog list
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
