---
layout: app

permalink: /Email/
description: "A fast, local-first email app"
license: "MIT"

icons:
  - Email/icons/128x128/mail-app.png
screenshots:
- https://raw.githubusercontent.com/rickhall/email/main/docs/screenshots/inbox.png

authors:
  - name: "rickhall"
    url: "https://github.com/rickhall"

links:
  - type: GitHub
    url: rickhall/email
  - type: Download
    url: https://github.com/rickhall/email/releases

desktop:
  Desktop Entry:
    Categories: Network
    Comment: A fast, local-first email app
    Exec: mail-app %u
    StartupWMClass: mail-app
    Icon: mail-app
    Name: Email
    Terminal: false
    Type: Application
    MimeType: x-scheme-handler/mailto
  AppImageHub:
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
  ID: dev.mailclient.desktop
  Name:
    C: Email
  Summary:
    C: A fast, local-first email app
  Description:
    C: >-
      <p>All your accounts in one window: Gmail, Outlook and Microsoft 365, and any IMAP server.
            Your mail is kept on your computer, so the list scrolls through tens of thousands of
            messages at once and opening one is instant.</p>
      <ul>
        <li>Conversations grouped across folders</li>
        <li>Search as you type, with from:, to: and subject:</li>
        <li>Tags that sync with Thunderbird (Outlook categories on Microsoft accounts)</li>
        <li>Snooze, undo send, and a keyboard shortcut for everything</li>
        <li>Export an account&apos;s mail as mbox files</li>
      </ul>
  ProjectLicense: MIT
  Categories:
  - Network
  - Email
  Url:
    homepage: https://github.com/rickhall/email
    bugtracker: https://github.com/rickhall/email/issues
  Launchable:
    desktop-id:
    - Email.desktop
  Provides:
    binaries:
    - mail-app
  Screenshots:
  - default: true
    caption:
      C: Accounts and folders, the message list, and a conversation
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/rickhall/email/main/docs/screenshots/inbox.png
      lang: C
  - caption:
      C: A compose window with address suggestions
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/rickhall/email/main/docs/screenshots/compose.png
      lang: C
  - caption:
      C: Search as you type
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/rickhall/email/main/docs/screenshots/search.png
      lang: C
  ContentRating:
    oars-1.1: {}
---
