---
layout: app

permalink: /Rustidian/
description: "Native Markdown notebook for local vaults"
license: "MIT"

icons:
  - Rustidian/icons/512x512/rustidian.png

screenshots:
  - Rustidian/screenshot.png

authors:
  - name: "MasihMoafi"
    url: "https://github.com/MasihMoafi"

links:
  - type: GitHub
    url: MasihMoafi/rustidian
  - type: Download
    url: https://github.com/MasihMoafi/rustidian/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Rustidian
    Comment: Local Markdown notes and source code
    Exec: rustidian %f
    Icon: rustidian
    Terminal: false
    Categories: Office
    Keywords: Markdown
    StartupWMClass: rustidian
    X-AppImage-Version: 0.1.10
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
  ID: io.github.masihmoafi.rustidian
  Name:
    C: Rustidian
  Summary:
    C: Native Markdown notebook for local vaults
  Description:
    C: >-
      <p>Rustidian is a fast, native Markdown notebook for Linux. Your notes stay as plain files in ordinary folders; no account
      is needed.</p>
  
      <p>It opens Obsidian-format vaults. It is an independent project and is not affiliated with Obsidian.</p>
  
      <ul>
        <li>Live, source and reading modes</li>
        <li>Wiki links, backlinks and search</li>
        <li>Tasks, tables, callouts and Mermaid diagrams</li>
        <li>Daily notes, templates, bookmarks and graph views</li>
      </ul>
  ProjectLicense: MIT
  Categories:
  - Office
  - TextEditor
  Url:
    homepage: https://github.com/MasihMoafi/rustidian
    bugtracker: https://github.com/MasihMoafi/rustidian/issues
  Launchable:
    desktop-id:
    - io.github.masihmoafi.rustidian.desktop
  Provides:
    binaries:
    - rustidian
  Releases:
  - version: 0.1.10
    unix-timestamp: 1796947200
  - version: 0.1.9
    unix-timestamp: 1795824000
  - version: 0.1.8
    unix-timestamp: 1795478400
  - version: 0.1.7
    unix-timestamp: 1795305600
  - version: 0.1.6
    unix-timestamp: 1793750400
  ContentRating:
    oars-1.1: {}
---
