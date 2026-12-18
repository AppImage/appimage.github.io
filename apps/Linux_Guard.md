---
layout: app

permalink: /Linux_Guard/
description: "Virus scanner, Downloads watch and firewall helper built on ClamAV"
license: "GPL-2.0-only"

icons:
  - Linux_Guard/icons/128x128/io.github.anyones2019_cloud.LinuxGuard.png

screenshots:
  - Linux_Guard/screenshot.png

authors:
  - name: "anyones2019-cloud"
    url: "https://github.com/anyones2019-cloud"

links:
  - type: GitHub
    url: anyones2019-cloud/linux-guard
  - type: Download
    url: https://github.com/anyones2019-cloud/linux-guard/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Linux Guard
    GenericName: Virus scanner and firewall
    Comment: Scan for malware, watch Downloads, check email attachments, harden the
      firewall
    Exec: AppRun gui
    Icon: io.github.anyones2019_cloud.LinuxGuard
    Terminal: false
    Categories: System
    Keywords: antivirus
    StartupWMClass: linux-guard
    X-AppImage-Name: Linux Guard
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|anyones2019-cloud|linux-guard|latest|Linux-Guard-*x86_64.AppImage.zsync
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: static
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.34
    X-AppImage-Payload-License: GPL-2.0

appdata:
  Type: desktop-application
  ID: io.github.anyones2019_cloud.LinuxGuard
  Name:
    C: Linux Guard
  Summary:
    C: Virus scanner, Downloads watch and firewall helper built on ClamAV
  Description:
    C: >-
      <p>Linux Guard is a desktop front end for the ClamAV virus scanner. It scans files and folders on request,
            watches your Downloads folder and scans new files, and checks attachments in mail stored by Thunderbird,
            KMail and Evolution.</p>
      <p>Detected files are moved to a locked quarantine. Zip and tar archives and emails are cleaned where possible.
            Clean files are only ever read, never changed.</p>
      <p>It can run scheduled scans, and it scans USB drives, memory cards and CDs or DVDs when they are opened.
            An optional master password stops other people switching the protection off.</p>
      <p>It also uses the Linux Malware Detect signatures and the YARA Forge rules, and it can switch the firewalld
            default zone to a stricter one if you ask it to (this asks for your password and can be undone).</p>
      <p>Linux Guard is not an official ClamAV, Cisco Talos, Linux Malware Detect or YARA product. No scanner finds
            everything, and this program cannot stop a flood of traffic from reaching your internet connection.</p>
  ProjectLicense: GPL-2.0-only
  Categories:
  - System
  - Security
  Keywords:
    C:
    - antivirus
    - malware
    - clamav
    - firewall
  Url:
    homepage: https://github.com/anyones2019-cloud/linux-guard
    bugtracker: https://github.com/anyones2019-cloud/linux-guard/issues
  Launchable:
    desktop-id:
    - io.github.anyones2019_cloud.LinuxGuard.desktop
  Provides:
    binaries:
    - linux-guard
  Releases:
  - version: 1.0.9
    unix-timestamp: 1797033600
    description:
      C: >-
        <p>On stock GNOME (Fedora Workstation) the tray icon can now be switched on without a terminal: Linux Guard
                turns the AppIndicator extension on if it is installed, or shows an &quot;Enable top-bar tray icon&quot; button
        that
                installs it through the normal password window.</p>
  - version: 1.0.8
    unix-timestamp: 1796947200
    description:
      C: >-
        <p>The window no longer shakes during a full scan. Follows the desktop&apos;s light or dark mode and accent
                colour, with status colours readable in both. Settings is split into one page per group. Scheduled scans
                are visible on the main page, with separate quick and full schedules set in plain English. The installer
                can fall back to the download parts.</p>
  - version: 1.0.7
    unix-timestamp: 1796860800
    description:
      C: >-
        <p>One-line installer (install.sh). A tray icon (i3, Sway, Hyprland, KDE, XFCE, Cinnamon, GNOME with AppIndicator)
                and a once-a-day notice with a checked one-click update when a newer release is out (can be turned off). The
        bundled YARA module is now built on Ubuntu 22.04, so
                the AppImage starts on systems with glibc 2.35 (Ubuntu 22.04, Linux Mint 21) and the build refuses
                any file that needs a newer glibc. Includes everything since 1.0.4: scheduled scans, USB and disc
                scans, a master password, ufw support, no password windows just to look, and the new icon.</p>
  - version: 1.0.6
    unix-timestamp: 1796860800
    description:
      C: >-
        <p>Firewall support for ufw (Ubuntu, Debian, Arch, CachyOS) next to firewalld. Reading the firewall
                status never asks for a password any more; Harden and Undo ask once. The window icon, notification
                icon and small-window layout are fixed, a disc is announced only once, and install adds a
                linux-guard command for app launchers.</p>
  - version: 1.0.5
    unix-timestamp: 1796774400
    description:
      C: >-
        <p>Scheduled scans (daily, weekly, monthly or yearly, quick or full), automatic scans of USB drives,
                memory cards and CDs/DVDs when they are opened, an optional master password that protects the settings,
                a new icon, and a &quot;Report a bug&quot; button. The window now also starts on minimal systems that lack
                libxkbcommon-x11 or libxcb-cursor.</p>
  - version: 1.0.4
    unix-timestamp: 1796601600
    description:
      C: >-
        <p>The app ID is now io.github.anyones2019_cloud.LinuxGuard, so the AppStream metadata passes
                validation for AppImageHub. Menu entries and icons left by older versions are moved to the new ID.</p>
  - version: 1.0.3
    unix-timestamp: 1796601600
    description:
      C: >-
        <p>The YARA module is built with OpenSSL 3.5.10 instead of OpenSSL 1.1.1w. System-private
                folders in /tmp are reported on one line.</p>
  - version: 1.0.2
    unix-timestamp: 1796601600
    description:
      C: >-
        <p>Virus signatures are refreshed before scans, scans no longer report a blank error for unreadable files,
                uninstall now restores the firewall, and many smaller fixes.</p>
  - version: 1.0.1
    unix-timestamp: 1796515200
  - version: 1.0.0
    unix-timestamp: 1796515200
  ContentRating:
    oars-1.1: {}
---
