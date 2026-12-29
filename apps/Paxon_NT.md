---
layout: app

permalink: /Paxon_NT/
description: "Packet-radio terminal for AX.25"
license: "MIT"

icons:
  - Paxon_NT/icons/256x256/paxon.png
screenshots:
- https://raw.githubusercontent.com/udvlp/Paxon-NT/main/resources/screenshots/main-en.png

authors:
  - name: "udvlp"
    url: "https://github.com/udvlp"

links:
  - type: GitHub
    url: udvlp/Paxon-NT
  - type: Download
    url: https://github.com/udvlp/Paxon-NT/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Paxon
    GenericName: Packet-Radio Terminal
    GenericName[de]: Packet-Radio-Terminal
    Comment: AX.25 packet-radio terminal (AXUDP, KISS, 6PACK, host mode)
    Comment[de]: AX.25-Packet-Radio-Terminal (AXUDP, KISS, 6PACK, Hostmode)
    Exec: paxon
    Icon: paxon
    Terminal: false
    Categories: Network
    Keywords: packet
    StartupWMClass: paxon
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
  ID: app.paxon.Paxon
  Name:
    C: Paxon
  Summary:
    C: Packet-radio terminal for AX.25
  Description:
    C: >-
      <p>Paxon is a packet-radio terminal for radio amateurs: AX.25 connections over AXUDP and over KISS, 6PACK and host-mode
      TNCs on a serial port, file transfer with Didadit, AutoBin and 7Plus, a station database and remote commands.</p>
  
      <p>This is the Rust version of the Windows program of the same name. It looks like Paxon on Windows 11 and runs on Linux,
      macOS and Windows.</p>
  ProjectLicense: MIT
  Categories:
  - Network
  - HamRadio
  Keywords:
    C:
    - packet
    - radio
    - ax25
    - amateur
    - ham
  Url:
    homepage: https://www.paxon.app/
    bugtracker: https://github.com/udvlp/Paxon-NT/issues
  Launchable:
    desktop-id:
    - paxon.desktop
  Provides:
    binaries:
    - paxon
  Screenshots:
  - default: true
    caption:
      C: The main window, connected to a node
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/udvlp/Paxon-NT/main/resources/screenshots/main-en.png
      width: 1708
      height: 1670
      lang: C
  Releases:
  - version: 4.0.4065
    unix-timestamp: 1798416000
  - version: 4.0.4064
    unix-timestamp: 1798416000
  - version: 4.0.4063
    unix-timestamp: 1798416000
  - version: 4.0.4062
    unix-timestamp: 1798416000
  - version: 4.0.4061
    unix-timestamp: 1798329600
  - version: 4.0.4060
    unix-timestamp: 1798329600
  - version: 4.0.4059
    unix-timestamp: 1798243200
  - version: 4.0.4058
    unix-timestamp: 1798243200
  - version: 4.0.4057
    unix-timestamp: 1798243200
  - version: 4.0.4056
    unix-timestamp: 1798243200
  - version: 4.0.4055
    unix-timestamp: 1798156800
  - version: 4.0.4054
    unix-timestamp: 1798156800
  - version: 4.0.4053
    unix-timestamp: 1798156800
  - version: 4.0.4052
    unix-timestamp: 1798156800
  - version: 4.0.4051
    unix-timestamp: 1798156800
  - version: 4.0.4050
    unix-timestamp: 1798070400
  - version: 4.0.4049
    unix-timestamp: 1798070400
  - version: 4.0.4048
    unix-timestamp: 1798070400
  - version: 4.0.4047
    unix-timestamp: 1797897600
  - version: 4.0.4046
    unix-timestamp: 1797897600
  - version: 4.0.4045
    unix-timestamp: 1797897600
  - version: 4.0.4044
    unix-timestamp: 1797897600
  - version: 4.0.4043
    unix-timestamp: 1797811200
  - version: 4.0.4042
    unix-timestamp: 1797811200
  - version: 4.0.4041
    unix-timestamp: 1797811200
  - version: 4.0.4040
    unix-timestamp: 1797811200
  - version: 4.0.4039
    unix-timestamp: 1797724800
  - version: 4.0.4038
    unix-timestamp: 1797724800
  - version: 4.0.4037
    unix-timestamp: 1797724800
  - version: 4.0.4036
    unix-timestamp: 1797638400
  - version: 4.0.4035
    unix-timestamp: 1797638400
  - version: 4.0.4034
    unix-timestamp: 1797552000
  - version: 4.0.4033
    unix-timestamp: 1797552000
  - version: 4.0.4032
    unix-timestamp: 1797465600
  - version: 4.0.4031
    unix-timestamp: 1797379200
  - version: 4.0.4030
    unix-timestamp: 1797379200
  - version: 4.0.4029
    unix-timestamp: 1797379200
  - version: 4.0.4028
    unix-timestamp: 1797292800
  - version: 4.0.4027
    unix-timestamp: 1797292800
  - version: 4.0.4026
    unix-timestamp: 1797292800
  - version: 4.0.4025
    unix-timestamp: 1797292800
  - version: 4.0.4024
    unix-timestamp: 1797292800
  - version: 4.0.4023
    unix-timestamp: 1797206400
  - version: 4.0.4022
    unix-timestamp: 1797206400
  - version: 4.0.4021
    unix-timestamp: 1797206400
  - version: 4.0.4020
    unix-timestamp: 1797206400
  - version: 4.0.4019
    unix-timestamp: 1797206400
  - version: 4.0.4018
    unix-timestamp: 1797120000
  - version: 4.0.4017
    unix-timestamp: 1797120000
  - version: 4.0.4016
    unix-timestamp: 1797120000
  - version: 4.0.4015
    unix-timestamp: 1797120000
  - version: 4.0.4014
    unix-timestamp: 1797120000
  - version: 4.0.4013
    unix-timestamp: 1797033600
  - version: 4.0.4011
    unix-timestamp: 1797033600
  - version: 4.0.4010
    unix-timestamp: 1797033600
  - version: 4.0.4009
    unix-timestamp: 1796947200
  - version: 4.0.4008
    unix-timestamp: 1796947200
  - version: 4.0.4007
    unix-timestamp: 1796860800
  - version: 4.0.4006
    unix-timestamp: 1796860800
  - version: 4.0.4005
    unix-timestamp: 1796860800
  - version: 4.0.4004
    unix-timestamp: 1796774400
  - version: 4.0.4003
    unix-timestamp: 1796774400
  - version: 4.0.4002
    unix-timestamp: 1796774400
  ContentRating:
    oars-1.1: {}
---
