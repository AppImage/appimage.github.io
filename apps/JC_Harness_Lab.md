---
layout: app

permalink: /JC_Harness_Lab/
description: "Wire harness and PCB design with real connectors"
license: "LicenseRef-proprietary"

icons:
  - JC_Harness_Lab/icons/1024x1024/jc-harnesslab.png
screenshots:
- https://jcharnesslabs.com/ft/appstream/route-machine.png

authors:

links:
  - type: Download
    url: https://jcharnesslabs.com/JC-HarnessLab-Demo-x86_64.AppImage

desktop:
  Desktop Entry:
    Name: JC Harness Lab
    Exec: AppRun --no-sandbox %U
    Terminal: false
    Type: Application
    Icon: jc-harnesslab
    StartupWMClass: JC HarnessLab
    X-AppImage-Version: 8.6.0
    Comment: 'JC Harness Lab - wire harness and PCB design: real connectors, pinouts,
      cut lists, wire lists, BOMs, Loom Studio, Test Sim and 3D Route.'
    Categories: Development
    Keywords: harness
  AppImageHub:
    X-AppImage-Signature: 'directory ''/home/runner/.gnupg'' created keybox ''/home/runner/.gnupg/pubring.kbx''
      created [don''t know]: invalid packet (ctb=0a) no signature found the signature
      could not be verified. Please remember that the signature file (.sig or .asc)
      should be the first file given on the command line.'
    X-AppImage-Type: 2
    X-AppImage-Architecture: x86_64
    X-AppImage-Libc: host
    X-AppImage-Runtime: dynamic
    X-AppImage-Self-Contained: false
    X-AppImage-Glibc-Required: GLIBC_2.25

appdata:
  Type: desktop-application
  ID: com.jcharnesslabs.harnesslab
  Name:
    C: JC Harness Lab
  Summary:
    C: Wire harness and PCB design with real connectors
  Description:
    C: >-
      <p>JC Harness Lab is a desktop design tool for wire harnesses and printed circuit boards, built for harness shops, equipment
      makers and the engineers and technicians who document their wiring.</p>
  
      <p>You draw with real connectors and Harness Lab writes the paperwork for you. The library holds 177 connector families
      rebuilt from the makers&apos; drawings, including Deutsch DT and DTM, AMPSEAL, Molex, TE, Aptiv Metri-Pack, JST, Anderson
      and M12. As you wire, the pinout tables, wire list, cut list and bill of materials fill themselves in.</p>
  
      <ul>
        <li>Loom Studio draws the harness the way it is built: coverings, tees, splices, breakouts and ring terminals</li>
        <li>3D Route lays the harness on a 3D model of your machine and sends real lengths back to the drawing</li>
        <li>System view plugs several harnesses together and traces every circuit end to end</li>
        <li>Test Sim powers the harness up to show current, voltage drop and faults</li>
        <li>Schematics, PCB layout and routing in the same app</li>
      </ul>
  
      <p>This is the free demo: parts per drawing and exports are limited, and exports are watermarked. It unlocks to the full
      version from inside the app. Works fully offline.</p>
  ProjectLicense: LicenseRef-proprietary
  Categories:
  - Development
  - Engineering
  - Electronics
  Keywords:
    C:
    - harness
    - wiring
    - PCB
    - schematic
    - connector
  Url:
    homepage: https://jcharnesslabs.com
    help: https://jcharnesslabs.com/support
  Launchable:
    desktop-id:
    - jc-harnesslab.desktop
  Screenshots:
  - default: true
    caption:
      C: '3D Route: lay the harness on the machine'
    thumbnails: []
    source-image:
      url: https://jcharnesslabs.com/ft/appstream/route-machine.png
      lang: C
  - caption:
      C: The connector library
    thumbnails: []
    source-image:
      url: https://jcharnesslabs.com/ft/appstream/connectors.png
      lang: C
  - caption:
      C: 'System view: harnesses plugged together'
    thumbnails: []
    source-image:
      url: https://jcharnesslabs.com/ft/appstream/system-view.png
      lang: C
  - caption:
      C: Company part numbers on the BOM
    thumbnails: []
    source-image:
      url: https://jcharnesslabs.com/ft/appstream/part-numbers.png
      lang: C
  Releases:
  - version: 8.6.0
    unix-timestamp: 1796774400
  ContentRating:
    oars-1.1: {}

electron: {"name":"jc-harnesslab","productName":"JC HarnessLab","version":"8.6.0","description":"Harness & PCB Schematic Studio — native desktop edition","author":"Jayden Cone","license":"UNLICENSED","private":true,"main":"src/main.js","updates":{"site":"https://jcharnesslabs.com"},"release":{"siteFolder":"C:\\Users\\jayde\\OneDrive\\Desktop\\DD\\jclabs-site"},"homepage":"https://jcharnesslabs.com","edition":"demo"}
---
