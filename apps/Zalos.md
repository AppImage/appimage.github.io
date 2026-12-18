---
layout: app

permalink: /Zalos/
description: "Ultra-lightweight native Qt6 desktop client for Zalo on Linux"
license: "MIT AND BSD-3-Clause AND OFL-1.1"

icons:
  - Zalos/icons/scalable/zalos.svg
screenshots:
- https://zalos.pages.dev/assets/app-ui-light.png

authors:
  - name: "cpfriend1721994"
    url: "https://github.com/cpfriend1721994"

links:
  - type: GitHub
    url: cpfriend1721994/zalos
  - type: Download
    url: https://github.com/cpfriend1721994/zalos/releases

desktop:
  Desktop Entry:
    Name: Zalos
    Comment: Lightweight native Qt6 (C++/QML) client for Zalo on Linux
    Comment[vi]: Ứng dụng Zalo Desktop native hiệu năng cao, siêu nhẹ (C++/Qt6) cho
      Linux
    Exec: zalos %u
    Icon: zalos
    Terminal: false
    Type: Application
    Categories: Network
    Keywords: zalo
    StartupWMClass: zalos
    MimeType: x-scheme-handler/zalo
    X-GNOME-UsesNotifications: true
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|cpfriend1721994|zalos|latest|Zalos-*-x86_64.AppImage.zsync
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.35
    X-AppImage-Payload-License: MIT

appdata:
  Type: desktop-application
  ID: io.github.cpfriend1721994.zalos
  Name:
    C: Zalos
  Summary:
    C: Ultra-lightweight native Qt6 desktop client for Zalo on Linux
  Description:
    C: >-
      <p>Zalos is an open-source, ultra-lightweight native Linux messaging client for Zalo built with Qt6 (C++17 and QML).
            It delivers a tiny memory footprint (~40-65MB RAM), sub-second cold startup, smooth 60 FPS graphics (software renderer
      by default, optional GPU acceleration),
            native Wayland and X11 support, adaptive system theming, and local End-to-End Encryption (E2EE) database synchronization.</p>
      <ul>
        <li>Native Wayland and Xorg dual-engine support with smooth Client-Side Decorations (CSD).</li>
        <li>Adaptive Dark/Light theme following GNOME (Adwaita) and KDE (Breeze) desktop settings.</li>
        <li>Native C++ cryptographic verification for E2EE message history (db-cross-v4).</li>
        <li>StatusNotifierItem system tray integration with dynamic unread message badge count.</li>
        <li>Ultra-low resource consumption: starts instantaneously with minimal CPU and RAM usage (~40–65 MB).</li>
        <li>1-1 and group voice/video calling engine with OpenH264 video encoding.</li>
        <li>Desktop utilities: screenshot capture (Ctrl+Alt+S), file transfer, location map previews, zBusiness tools, Kiki
      assistant and My Documents browser.</li>
      </ul>
  DeveloperName:
    C: Zalos Contributors
  ProjectLicense: MIT AND BSD-3-Clause AND OFL-1.1
  Url:
    homepage: https://zalos.pages.dev/
    bugtracker: https://github.com/cpfriend1721994/zalos/issues
  Launchable:
    desktop-id:
    - zalos.desktop
  Provides:
    binaries:
    - zalos
  Screenshots:
  - default: true
    caption:
      C: Zalos Light Theme
    thumbnails: []
    source-image:
      url: https://zalos.pages.dev/assets/app-ui-light.png
      lang: C
  - caption:
      C: Zalos Dark Theme
    thumbnails: []
    source-image:
      url: https://zalos.pages.dev/assets/app-ui-dark.png
      lang: C
  Releases:
  - version: 1.4.2
    unix-timestamp: 1796428800
    description:
      C: >-
        <p>Fixes Zalos closing right after launch under Firejail, keeps scheduled messages and the existing database safe during
        sign-out and PC backup import, stops reclaiming a session opened elsewhere, keeps unread counts and group history loading,
        applies graphics changes on restart, and fixes the search shortcut on the lock screen, online status in profiles and
        several small interface issues. Destructive actions now ask for confirmation, reminder dates are checked, and memory
        from Mark as read is released.</p>
  - version: 1.4.1
    unix-timestamp: 1796342400
    description:
      C: >-
        <p>Opens zalo:// and zalo.me links in Zalos, gives every menu the same look and sizes it to its longest item, prints
        pictures through the system print dialog with a clear message when no printer is set up, and fixes the Add member button
        in group chats, the blurry GIF icon, the photo viewer toolbars at larger interface sizes, a grey flash when opening
        a chat in the dark theme and AppImage startup on minimal systems. The System theme card in Settings now previews your
        desktop&apos;s real colours. The Language setting now uses the same buttons as Interface scale, more of the interface
        is compiled ahead of time for faster responses, and an unused Qt module is dropped from the packages.</p>
  - version: 1.4.0
    unix-timestamp: 1796256000
    description:
      C: >-
        <p>Adds a hover reaction bar on messages, scrubs recalled message text and attachments from local storage and backups,
        drops recalled or expired reply targets before sending, discards aborted media downloads and isolates shared download
        ownership, folds multi-line chat previews, moves the codebase to Qt 6.8 LTS, C++20 and Snap core26, and bundles Qt 6.11.3,
        FFmpeg 7.1.6 and libjxl 0.13.0.</p>
  - version: 1.3.6
    unix-timestamp: 1796169600
    description:
      C: >-
        <p>Adds right-click actions on message search results, media keys and desktop media widget control for voice messages,
        Ctrl+Up and Ctrl+Down reply shortcuts, sign-in with the current Zalo Web version and QR flow, and safer retries for
        interrupted downloads. Fixes welcome buttons overlapping and long labels being cut off at larger interface sizes in
        Settings, Contacts and Conversation info, and sizes drop-down lists to their text.</p>
  - version: 1.3.5
    unix-timestamp: 1796083200
    description:
      C: >-
        <p>Keeps the most recent stickers in the local cache when it is full, and aligns the compact chat layout with the chat
        list at scaled interface sizes.</p>
  - version: 1.3.4
    unix-timestamp: 1795996800
    description:
      C: >-
        <p>Adds an in-app update banner, an optional Zalos window frame, live interface scaling (80% to 150%, with 110% added)
        without restart, OKLab dark system theme contrast improvements, an auto-saved local media archive and checksum-verified
        .zbak data export/import, watched video cache management, bundled fcitx5 and GNOME Wayland Qt plugins, Snap launch and
        autostart fixes, group call fixes, and chat list label and badge fixes.</p>
  - version: 1.3.3
    unix-timestamp: 1795824000
    description:
      C: >-
        <p>Zalos now fits narrow and short windows (down to 360x420) with a phone-style one-column layout, and Esc, Back or
        a touchpad swipe returns to the chat list. New: select several messages to copy, forward or delete; photo albums; a
        GIF tab; Important and Urgent messages; mark as read; @ mention badges; undo when deleting a conversation; voice message
        seek and speed; drag and drop into the attachment tray; file download progress and a choosable download folder; automatic
        update checks; search results in tabs and a result list for search inside a chat; message actions that match each message
        type; scroll bars on every list. Fixed muted chats still notifying, app lock after sleep and during calls, and recalled
        messages in notifications.</p>
  - version: 1.3.2
    unix-timestamp: 1795651200
    description:
      C: >-
        <p>Added a dedicated Chat Settings section with chat background options and a configurable default quick emoji (composer
        quick-send and message hover quick-react), tray menu toggles for notifications and Settings, 80%-150% interface scaling
        in Settings &gt; Appearance, and multi-monitor X11 / Wayland portal screen sharing. Also fixes faster phone history
        import, iOS Sync v2 streaming zstd batches, --force-sync-v2 startup handling, poll vote locking, unfriended users reappearing
        after restart, voice note re-recording, call microphone recovery after unplugging, screenshot window state preservation,
        and video calls and playback without hardware acceleration.</p>
  - version: 1.3.1
    unix-timestamp: 1795564800
    description:
      C: >-
        <p>Fixed restarting Zalos (such as toggling hardware acceleration in Settings) leaving the previous instance alive in
        the system tray and creating a duplicate app and status bar icon. Phone history sync now imports text messages, group
        polls and recalled messages, and expired photo and video placeholders keep their icons and actions when several are
        shown together. Adds middle-click autoscroll, faster mouse wheel and touchpad scrolling, and a refreshed linked-devices
        list in Settings &gt; About.</p>
  - version: 1.3.0
    unix-timestamp: 1795478400
    description:
      C: >-
        <p>Full zBusiness Tools API integration (live business profile lookup, product catalog &amp; product CRUD, and server-synced
        auto-reply rules), Zalo-style OpenStreetMap tile preview cards with sender avatar pins for shared locations, full-width
        horizontal panoramic image rendering, NativeTextRendering COLRv1 emoji fixes, universal bundled Qt 6.8.3 LTS runtime
        with QML AOT compilation across .deb, .rpm, AppImage, Flatpak, Snap, and Nix, SQLite label caching for instant startup,
        desktop System Theme color/font synchronization fixes, responsive narrow-window (480x440+) layouts, async call device
        discovery, 32-frame pre-auth WebSocket queuing, non-blocking local file open, and DPR/memory optimizations. Also fixes
        the interface font falling back to the emoji font when the desktop font is missing (now Noto Sans), links that did not
        open in the browser (with a notice when no browser is installed) or could not be clicked, and zBusiness catalog error
        113; file choosers now use the desktop&apos;s native dialog, packages are about 4 MB smaller, and each architecture
        is compiled once for .deb, AppImage and .rpm.</p>
  - version: 1.2.10
    unix-timestamp: 1795392000
    description:
      C: >-
        <p>Fixed being stuck on &quot;Connecting to server&quot; (WebSocket error 501) on Qt 6.4, a crash with fractional scaling
        on Wayland, the AppImage falling back to its bundled Qt after a normal exit, the chat jumping back to the bottom while
        scrolling up, and missing images when opening conversations after reading photo+text sequences on your phone. Also keeps
        1-1 call relay servers alive during long ringing, adds seamless P2P-to-relay network handover and audio recovery across
        Wi-Fi/VPN changes, adds an Auto/Manual microphone gain toggle in the call device menu, improves two-phase Phone History
        Sync v2 with idle-phone wake-up and quote/mention/TTL metadata, and fixes group_poll host fallback and quote reply normalization.
        New installs now start in English, and the AppImage uses the system Qt only from 6.4 to 6.12.</p>
  - version: 1.2.9
    unix-timestamp: 1795132800
    description:
      C: >-
        <p>Zalo PC-style polls with a full vote dialog and all creation settings, chats read on the phone now sync as read,
        phone history sync no longer fails when the phone app goes to the background, poll voting fixes, lower image/video viewer
        memory, software rendering by default with automatic fallback when the GPU renderer fails, fewer required system packages,
        no crash on systems without media codecs, and a safer choice between the system and bundled Qt in the AppImage.</p>
  - version: 1.2.8
    unix-timestamp: 1795046400
    description:
      C: >-
        <p>Fixed call hangup signaling so ending accepted 1-1 or group calls cleanly terminates the remote peer, fixed group
        chat sidebar previews and notifications missing sender names, fixed photo clicks not opening the image viewer, and added
        performance, media-engine, and packaging hardening.</p>
  - version: 1.2.7
    unix-timestamp: 1794960000
    description:
      C: >-
        <p>Phone history sync v2 fallback (native OpenSSL 3 implementation), flexible system/runtime libzstd support, Qt 6.4
        QML compatibility fixes, and thread-safe avatar loading.</p>
  - version: 1.2.3
    unix-timestamp: 1794700800
    description:
      C: >-
        <p>Self-contained AppImage (~22 MB) with bundled Qt 6.4 fallback and glibc 2.35 compatibility (Ubuntu 22.04+ and other
        modern Linux distributions), canonical MIT license and AppStream validation fixes, and full Qt 6.4 QML compatibility
        across all components.</p>
  - version: 1.2.2
    unix-timestamp: 1794700800
    description:
      C: >-
        <p>Lower idle and active memory (scene-graph/GPU texture release when hidden to tray, MADV_COLD/KSM hints, GLIBC_TUNABLES,
        minimal Qt plugin path filtering, lazy QtMultimedia/FFmpeg and H.264 init, separate Avatar/Media RAM caches); pauses
        hidden animations, carousel and presence polling; non-blocking startup theme probes and lazy sticker store; incremental
        ContactModel and virtualized group member list; streaming 64 KiB ZDB4 decryption, batched off-thread mobile history
        sync and indexed offline SQLite queries; optimized 640x360 camera selection, active-stream group video decode and LTO
        release builds.</p>
  - version: 1.2.1
    unix-timestamp: 1794614400
    description:
      C: >-
        <p>Mobile history sync retries transient download errors; chat no longer jumps back to the newest message when scrolling
        up; accurate call status with microphone and speaker warnings; faster reconnects after network changes or resume; faster,
        lighter message and conversation lists; My Documents has its own button; chat info panel fits narrow windows.</p>
  - version: 1.2.0
    unix-timestamp: 1794355200
    description:
      C: >-
        <p>Calls run on Zalos&apos;s own C++ engine with no Node.js or Python needed; fixed a crash when starting a call; lower
        memory use from lazily created pages and menus and a dedicated image path for chat photos.</p>
  - version: 1.1.1
    unix-timestamp: 1794268800
    description:
      C: >-
        <p>Native C++ browser session reader, in-chat system notices and message logs for started/completed calls, mention cursor
        auto-positioning, unread group mentions filter in Direct tab, and call overlay controls alignment.</p>
  - version: 1.1.0
    unix-timestamp: 1794182400
    description:
      C: >-
        <p>Group voice and video calls with participant state, the My Documents media/file/link browser, Kiki Assistant and
        zBusiness tool destinations, call and group actions hidden on official accounts, contacts quick actions, and a hardened
        mobile history sync.</p>
  - version: 1.0.8
    unix-timestamp: 1794096000
    description:
      C: >-
        <p>Layered chat background blur, full-resolution cover and avatar images, faster packaging builds, unread badge resurrection
        fix, VoIP reject status handling, and session cookies scoped to Zalo domains.</p>
  - version: 1.0.7
    unix-timestamp: 1794009600
    description:
      C: >-
        <p>Interactive draft attachments bar for multi-file queueing, in-app image viewer annotation canvas with drawing tools,
        window geometry persistence, dock unread counter, audio-only incoming call acceptance, and ARM64 AppImage release packaging.</p>
  - version: 1.0.6
    unix-timestamp: 1794009600
    description:
      C: >-
        <p>Duplicate-message fix for mobile history resync (cliMsgId dedup), text emoticons rendered as emoji, a photo viewer
        that no longer initialises a media backend, and a minified GitHub Pages deployment.</p>
  - version: 1.0.5
    unix-timestamp: 1793923200
    description:
      C: >-
        <p>Idle memory trimming and cache optimizations, complete mobile history sync with 64-bit znoise resolution, in-app
        video playback, avatar/background viewer, and ARM64 Nix build fixes.</p>
  - version: 1.0.4
    unix-timestamp: 1793923200
    description:
      C: >-
        <p>First published release: pure Qt6 architecture, E2EE decryptor, and AppImage/RPM/.deb/Nix packaging for x86_64 and
        aarch64.</p>
  ContentRating:
    oars-1.1: {}
---
