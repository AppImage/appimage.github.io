---
layout: app

permalink: /OpenSSH_GUI/
description: "Manage SSH keys and SSH files"
license: "MIT"

icons:
  - OpenSSH_GUI/icons/scalable/io.github.frequency403.OpenSSH-GUI.svg
screenshots:
- https://raw.githubusercontent.com/frequency403/OpenSSH-GUI/v4.0.0/docs/images/main-window.png

authors:
  - name: "frequency403"
    url: "https://github.com/frequency403"

links:
  - type: GitHub
    url: frequency403/OpenSSH-GUI
  - type: Download
    url: https://github.com/frequency403/OpenSSH-GUI/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: OpenSSH GUI
    Comment: A graphical user interface for OpenSSH key management
    Icon: io.github.frequency403.OpenSSH-GUI
    Exec: "/usr/bin/OpenSSH_GUI"
    TryExec: "/usr/bin/OpenSSH_GUI"
    Categories: System
    Keywords: SSH
    Terminal: false
    StartupWMClass: OpenSSH_GUI
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|frequency403|OpenSSH-GUI|latest|OpenSSH-GUI-x86_64.AppImage.zsync
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.27
    X-AppImage-Payload-License: MIT

appdata:
  Type: desktop-application
  ID: io.github.frequency403.OpenSSH-GUI
  Name:
    C: OpenSSH GUI
  Summary:
    C: Manage SSH keys and SSH files
  Description:
    C: >-
      <p>OpenSSH GUI manages SSH keys and SSH files in one place, without ssh-keygen or a text editor. It works
                  locally, without a cloud service or telemetry.</p>
      <ul>
        <li>Generate RSA, ECDSA and ED25519 keys</li>
        <li>Upload a public key to a server and test the login, like ssh-copy-id</li>
        <li>Convert keys between OpenSSH and PuTTY formats</li>
        <li>Change passphrases, rename and delete keys</li>
        <li>Edit the SSH config with a form, a syntax check and a backup</li>
        <li>Edit known_hosts and authorized_keys, locally and on a connected server</li>
        <li>See, add and remove the keys of the SSH agent</li>
      </ul>
  ProjectLicense: MIT
  Categories:
  - System
  - Security
  Url:
    homepage: https://frequency403.github.io/OpenSSH-GUI/
    bugtracker: https://github.com/frequency403/OpenSSH-GUI/issues
    help: https://github.com/frequency403/OpenSSH-GUI/blob/main/docs/usage.md
    faq: https://frequency403.github.io/OpenSSH-GUI/#guides
  Icon:
    stock: io.github.frequency403.OpenSSH-GUI
  Launchable:
    desktop-id:
    - io.github.frequency403.OpenSSH-GUI.desktop
  Provides:
    binaries:
    - OpenSSH_GUI
  Screenshots:
  - default: true
    caption:
      C: All SSH keys in one window
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/frequency403/OpenSSH-GUI/v4.0.0/docs/images/main-window.png
      lang: C
  - caption:
      C: Editor for the SSH config
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/frequency403/OpenSSH-GUI/v4.0.0/docs/images/ssh-config-editor.png
      lang: C
  - caption:
      C: Keys of the SSH agent
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/frequency403/OpenSSH-GUI/v4.0.0/docs/images/ssh-agent.png
      lang: C
  Releases:
  - version: 4.0.0
    unix-timestamp: 1798675200
    description:
      C: >-
        <p>All windows have a new design. The buttons of the main window are in a toolbar above the keys, and removed
                            entries stay visible until you save. Unsaved changes are only discarded after a question.</p>
        <p>Search your keys and known hosts, copy a public key with one click, and use keyboard shortcuts or the menu of
                            a right click. Connecting to a server takes one step, and windows keep their size.</p>
        <p>Edit the sshd_config of a connected Linux server, as a form or as text. After a change, a second login
                            tests the access, and the previous version is restored if it fails. Outside of Flatpak, the
                            sshd_config of this computer can be edited, too.</p>
        <p>The application runs natively on Wayland. X11 is still used when there is no suitable Wayland compositor.</p>
  
        <p>The Git menu of a key can show your own servers: GitLab, Gitea, Forgejo, Bitbucket and others, with their own
                            SSH port.</p>
        <p>The settings have a new layout with everything on one page.</p>
  
        <p>A backup also contains certificates and the files in ~/.ssh that the SSH config includes. Keys that a
                            server already has can no longer be uploaded a second time, and the key list shows the complete
        key type after
                            it was reloaded.</p>
  ContentRating:
    oars-1.1: {}
---
