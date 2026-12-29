---
layout: app

permalink: /remaster_havoc/
description: "Native modern remaster engine for Rayman 3: Hoodlum Havoc"
license: "MIT"

icons:
  - remaster_havoc/icons/256x256/remaster-havoc.png
screenshots:
- https://raw.githubusercontent.com/JaChriCaeTob/remaster-havoc/master/assets/branding/banner.jpg

authors:
  - name: "JaChriCaeTob"
    url: "https://github.com/JaChriCaeTob"

links:
  - type: GitHub
    url: JaChriCaeTob/remaster-havoc
  - type: Download
    url: https://github.com/JaChriCaeTob/remaster-havoc/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Remaster Havoc
    Comment: 'Native modern remaster engine for Rayman 3: Hoodlum Havoc'
    Exec: remaster-havoc
    Icon: remaster-havoc
    Categories: Game
    StartupWMClass: remaster-havoc
    Terminal: false
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|JaChriCaeTob|remaster-havoc|latest|Remaster_Havoc-*-x86_64.AppImage.zsync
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
  ID: io.github.jachricaetob.remaster_havoc
  Name:
    C: Remaster Havoc
  Summary:
    C: 'Native modern remaster engine for Rayman 3: Hoodlum Havoc'
  Description:
    C: >-
      <p>Remaster Havoc is a native modern remaster engine written in Rust for
            Rayman 3: Hoodlum Havoc. It installs cleanly alongside your existing PC
            copy of the game without modifying or bundling original game assets.</p>
      <p>Features include native widescreen rendering, real-time dynamic lighting,
            PBR materials, volumetric effects, 3D positional audio, full controller
            support, achievements, and an instant toggle back to Classic 2003 visuals.</p>
  ProjectLicense: MIT
  Url:
    homepage: https://github.com/JaChriCaeTob/remaster-havoc
    bugtracker: https://github.com/JaChriCaeTob/remaster-havoc/issues
  Launchable:
    desktop-id:
    - remaster-havoc.desktop
  Screenshots:
  - default: true
    caption:
      C: 'Remaster Havoc — Rayman 3: Hoodlum Havoc Remastered'
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/JaChriCaeTob/remaster-havoc/master/assets/branding/banner.jpg
      lang: C
  Releases:
  - version: 1.13.0
    unix-timestamp: 1798502400
  ContentRating:
    oars-1.1:
      violence-cartoon: mild
---
