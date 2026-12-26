---
layout: app

permalink: /Keybund/
description: "The right SSH key and Git identity, automatically"
license: "GPL-3.0-only"

icons:
  - Keybund/icons/128x128/keybund-app.png
screenshots:
- https://raw.githubusercontent.com/firsttris/keybund/main/docs/screenshot-key.png

authors:
  - name: "firsttris"
    url: "https://github.com/firsttris"

links:
  - type: GitHub
    url: firsttris/keybund
  - type: Download
    url: https://github.com/firsttris/keybund/releases

desktop:
  Desktop Entry:
    Categories: Development
    Comment: 'SSH key manager: the right SSH key and Git identity, automatically'
    Exec: keybund-app
    StartupWMClass: keybund-app
    Icon: keybund-app
    Name: Keybund
    GenericName: SSH key manager
    Keywords: ssh
    Terminal: false
    Type: Application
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
    X-AppImage-Payload-License: GPL-3.0

appdata:
  Type: desktop-application
  ID: io.github.firsttris.keybund
  Name:
    C: Keybund
  Summary:
    C: The right SSH key and Git identity, automatically
  Description:
    C: >-
      <p>Keybund is an SSH key manager for anyone with more than one GitHub, GitLab or Bitbucket
            account, a key per client or a handful of servers: one key per account, per client and per
            server, and the right Git e-mail per folder.</p>
      <p>It writes plain OpenSSH and Git configuration (Include, includeIf, core.sshCommand) and gets
            out of the way: no agent, no daemon, nothing that has to keep running. Terminal, IDE and cron
            jobs pick the right key without Keybund.</p>
      <ul>
        <li>Create Ed25519 keys or take over the ones in ~/.ssh, including existing Host blocks</li>
        <li>Git folders and accounts: every repository below a folder pushes with its key and commits with its e-mail</li>
        <li>Servers: ssh, scp, rsync and sftp use the right key; &quot;add key&quot; works like ssh-copy-id</li>
        <li>A connection test in plain words, and &quot;Which key?&quot; asks Git and ssh what they really use</li>
        <li>A doctor with one-click fixes, commit signing with the SSH key, clone and archive</li>
      </ul>
  
      <p>Private keys are never read, passphrases never touch the command line, and host keys are
            confirmed before the first connection. Desktop app and command line, in English and German.</p>
  ProjectLicense: GPL-3.0-only
  Categories:
  - Development
  Keywords:
    C:
    - SSH
    - SSH key
    - Git
    - GitHub
    - GitLab
    - Bitbucket
    - Git identity
    - includeIf
    - ssh-keygen
    - ssh-copy-id
    - known_hosts
    - commit signing
  Url:
    homepage: https://firsttris.github.io/keybund/
    bugtracker: https://github.com/firsttris/keybund/issues
  Launchable:
    desktop-id:
    - Keybund.desktop
  Provides:
    binaries:
    - keybund-app
  Screenshots:
  - default: true
    caption:
      C: 'A key and where it is used: Git folders, accounts and servers'
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/firsttris/keybund/main/docs/screenshot-key.png
      lang: C
  - caption:
      C: All keys at a glance
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/firsttris/keybund/main/docs/screenshot-home.png
      lang: C
  - caption:
      C: The doctor checks the SSH and Git setup, with one-click fixes
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/firsttris/keybund/main/docs/screenshot-doctor.png
      lang: C
  - caption:
      C: Cloning into the right folder with the right key
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/firsttris/keybund/main/docs/screenshot-clone.png
      lang: C
  ContentRating:
    oars-1.1: {}
---
