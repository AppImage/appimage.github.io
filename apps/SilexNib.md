---
layout: app

permalink: /SilexNib/
description: "Pure-native Markdown notes, daily journal, EPUB/PDF &amp; handwriting notebook"
license: "LicenseRef-proprietary"

icons:
  - SilexNib/icons/scalable/silex.svg
screenshots:
- https://keithxc.github.io/silexnib/assets/hero-ecosystem.png

authors:
  - name: "keithxc"
    url: "https://github.com/keithxc"

links:
  - type: GitHub
    url: keithxc/silexnib
  - type: Download
    url: https://github.com/keithxc/silexnib/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Silex
    GenericName: Markdown Knowledge Base
    GenericName[zh_TW]: 個人知識庫
    GenericName[ja]: ナレッジベース
    GenericName[ko]: 개인 지식 베이스
    GenericName[de]: Wissensdatenbank
    Comment: Pure-native Markdown notes, daily journal, EPUB/PDF & handwriting notebook
    Exec: silex %F
    Icon: silex
    Terminal: false
    Categories: Office
    MimeType: text/markdown
    StartupWMClass: io.github.keithxc.Silex
  AppImageHub:
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: bundled
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: true

appdata:
  Type: desktop-application
  ID: io.github.keithxc.Silex
  Name:
    C: Silex
  Summary:
    C: Pure-native Markdown notes, daily journal, EPUB/PDF & handwriting notebook
  Description:
    C: >-
      <p>Silex (SilexNib) is a 100% pure-native, offline-first personal knowledge base,
            e-book reader, PDF annotator, and physical page-by-page handwriting notebook
            across Linux, macOS, iPad, and iPhone — built with a shared C++20 core, zero
            Electron, zero WebView, 5.1x lower RAM than Electron, zero accounts, zero
            telemetry, and completely free forever.</p>
      <p>Core capabilities in one clean local vault (zero hidden .silex config folders):</p>
  
      <ul>
        <li>Pure-Native Markdown Live Preview and Daily Notes: GFM tables, callouts, [[wikilinks]] with automatic link updates
      on file and folder renames, Tasks Rollup, syntax highlighting for 26+ languages, portable ./&lt;note&gt;.assets/ bundles,
      year-archived Daily Notes (00_journal/YYYY/YYYY-MM-DD.md), and borderless companion .snb handwriting sketches rendered
      directly below notes.</li>
        <li>Built-In Books Library and Pure-Native EPUB 2/3 + PDF Editor: Browse books by All, Reading, Folders, Authors, Format,
      or Language with 2-tier cover caching; open EPUB 2/3 books in 0.31 ms without WebView with 5 paper themes (including Soft
      Dark), collapsible TOC, #fragment bookmarks, and one-click Quote-to-Note; annotate ISO 32000-1 PDFs natively via PDFium
      (highlights, sticky notes, FreeText, vector /Ink, page organizer) with zero sidecars.</li>
        <li>Physical Page-by-Page Handwriting Notebooks (*.snb/ + ILP1): Fixed A5, B5, A4, and iPad 3:4 paper presets with mouse/keyboard
      editing on desktop and Metal Apple Pencil ink on iPad, one-click export to multi-page vector PDF and Xournal++ (.xopp),
      and an open CC0 1.0 Public Domain binary specification with C99 single-header SDKs and Python CLI.</li>
        <li>Headless SSH Terminal Mode (silex -cli): Strictly read-only terminal vault browser with zero X11/Wayland dependency,
      GUI-style mouse clicks and drag-to-copy (OSC 52 + local clipboard), retro D-Pad navigation, Books folder picker and EPUB
      TOC, SSH-probed two-layer graphics (Kitty native pixels and pure UTF-8 Sextant/Quadrant/Braille), and a built-in 5-language
      collapsible Manual.</li>
        <li>Zero-Server mTLS 1.3 LAN and Tailscale Sync: Pair Linux, macOS, iPad, and iPhone directly via one-time QR codes
      with SHA-256 certificate pinning, sub-400 ms QuickPush, monotonic CRDT handwriting merging, black-hole deletion protection,
      and optional systemd background sync daemon (silex-syncd).</li>
        <li>Multilingual UI: Strictly available in English, Taiwan Traditional Chinese (zh-TW), Japanese, Korean, and German,
      with full UTF-8 note content support and native CJK IME (Fcitx5) compatibility.</li>
      </ul>
  ProjectLicense: LicenseRef-proprietary
  Categories:
  - Office
  Url:
    homepage: https://keithxc.github.io/silexnib/
    bugtracker: https://github.com/keithxc/silexnib/issues
    help: https://keithxc.github.io/silexnib/support.html
  Launchable:
    desktop-id:
    - io.github.keithxc.Silex.desktop
  Provides:
    binaries:
    - silex
    - silex-syncd
  Screenshots:
  - default: true
    caption:
      C: SilexNib across Linux and macOS Desktop, iPad Pro Metal handwriting, and iPhone offline Books
    thumbnails: []
    source-image:
      url: https://keithxc.github.io/silexnib/assets/hero-ecosystem.png
      width: 1848
      height: 916
      lang: C
  - caption:
      C: Pure-native Markdown Live Preview with Daily Notes, GFM tables, tasks, and wikilinks
    thumbnails: []
    source-image:
      url: https://keithxc.github.io/silexnib/assets/desktop-daily-note.png
      width: 1600
      height: 994
      lang: C
  - caption:
      C: Borderless sibling .snb handwriting sketch rendered directly below a Daily Note
    thumbnails: []
    source-image:
      url: https://keithxc.github.io/silexnib/assets/desktop-daily-sketch.png
      width: 1600
      height: 994
      lang: C
  - caption:
      C: Built-in 6-dimension offline Books Library for EPUB and PDF with cover caching
    thumbnails: []
    source-image:
      url: https://keithxc.github.io/silexnib/assets/desktop-books-library.png
      width: 1600
      height: 994
      lang: C
  - caption:
      C: Zero-WebView pure-native EPUB 3 reader with warm paper themes and Quote-to-Note
    thumbnails: []
    source-image:
      url: https://keithxc.github.io/silexnib/assets/desktop-epub-reader.png
      width: 1600
      height: 994
      lang: C
  - caption:
      C: Physical page-by-page .snb handwriting notebook editor with vector PDF and Xournal++ export
    thumbnails: []
    source-image:
      url: https://keithxc.github.io/silexnib/assets/desktop-notebook.png
      width: 1600
      height: 994
      lang: C
  - caption:
      C: Zero-server mTLS 1.3 LAN and Tailscale Sync Circle with SHA-256 QR pairing
    thumbnails: []
    source-image:
      url: https://keithxc.github.io/silexnib/assets/desktop-sync-circle.png
      width: 1400
      height: 1161
      lang: C
  - caption:
      C: Headless SSH terminal viewer (silex -cli) with Kitty Graphics native pixels and drag-to-copy
    thumbnails: []
    source-image:
      url: https://keithxc.github.io/silexnib/assets/cli-kitty-native.png
      width: 1600
      height: 959
      lang: C
  Releases:
  - version: 1.0.2
    unix-timestamp: 1796083200
    description:
      C: >-
        <p>Adds headless SSH terminal mode (silex -cli) with GUI mouse drag-to-copy (OSC 52), retro D-Pad navigation, Books
        folder picker and EPUB TOC, two-layer adaptive graphics, self-contained private-glibc AppImage runtime via sharun, and
        X11 initial WM_NAME and Linux font sizing polish.</p>
  - version: 1.0.1
    unix-timestamp: 1795996800
  - version: 1.0.0
    unix-timestamp: 1795824000
  ContentRating:
    oars-1.1: {}
---
