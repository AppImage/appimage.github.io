---
layout: app

permalink: /SOLIDSO/
description: "Parametric 3D CAD for parts, sheet metal and drawings"
license: "LicenseRef-proprietary=https://www.solidso.com/LicenseRef-proprietary=https://www.solidso.com/"

icons:
  - SOLIDSO/icons/128x128/de.solidtechnics.solidso.png
screenshots:
- https://www.solidso.com/assets/img/flathub/part.png

authors:

links:
  - type: Download
    url: https://www.solidso.com/downloads/solidso-latest-x86_64.AppImage

desktop:
  Desktop Entry:
    Type: Application
    Name: SOLIDSO
    GenericName: 3D CAD
    Comment: 'Parametric 3D CAD: sketch, constrain, extrude, and change a parameter
      to rebuild'
    Exec: solidso %f
    TryExec: solidso
    Icon: de.solidtechnics.solidso
    Terminal: false
    StartupNotify: true
    StartupWMClass: de.solidtechnics.solidso
    Categories: Graphics
    Keywords: cad
    MimeType: application/x-solidso-part
    X-Flatpak-RenamedFrom: ai.storyteller.solvecraft.desktop
    X-AppImage-Version: 2.0.8
  AppImageHub:
    X-AppImage-UpdateInformation: zsync|https://www.solidso.com/downloads/solidso-latest-x86_64.AppImage.zsync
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

appdata:
  Type: desktop-application
  ID: de.solidtechnics.solidso
  Name:
    C: SOLIDSO
  Summary:
    C: Parametric 3D CAD for parts, sheet metal and drawings
  Description:
    C: >-
      <p>SOLIDSO is a parametric 3D CAD program built natively for Linux. Sketch, extrude and
            revolve parts, design sheet metal with flat patterns and bend tables, build welded frames
            from standard profiles with a cut list, put parts together in assemblies with joints, and
            create production drawings with dimensions, hole notes, sections, details and a custom
            title block – all in one program.</p>
      <ul>
        <li>Parts with sketches, constraints and a feature history</li>
        <li>Sheet metal with flat patterns and bend tables</li>
        <li>Welded frames from standard profiles, with a cut list</li>
        <li>Assemblies with joints</li>
        <li>Production drawings with sections, details and a custom title block</li>
        <li>3D printing tools: printable threads, fit helpers and printability checks</li>
        <li>STEP, DXF, STL and 3MF import and export</li>
      </ul>
  
      <p>The free edition has no time limit. A licence unlocks saving, drawings, sheet metal and
            exports at a low yearly price. SOLIDSO+ is the business licence: one code for all seats,
            a portal to manage computers and invoices, and the SOLIDSO PDM system included – it runs
            on your own server or NAS, so your design data stays in your company.</p>
  ProjectLicense: LicenseRef-proprietary=https://www.solidso.com/
  Categories:
  - Graphics
  - 3DGraphics
  - Engineering
  Keywords:
    C:
    - CAD
    - 3D CAD
    - parametric
    - sheet metal
    - technical drawing
    - mechanical engineering
    - PDM
    - STEP
    - 3D printing
  Url:
    homepage: https://www.solidso.com/
    bugtracker: https://www.solidso.com/bug.html
    help: https://www.solidso.com/doc/index.html
  Icon:
    stock: de.solidtechnics.solidso
  Launchable:
    desktop-id:
    - de.solidtechnics.solidso.desktop
  Provides:
    binaries:
    - solidso
  Screenshots:
  - default: true
    caption:
      C: A part with its sketches and feature history
    thumbnails: []
    source-image:
      url: https://www.solidso.com/assets/img/flathub/part.png
      lang: C
  - caption:
      C: A production drawing with a section and the title block
    thumbnails: []
    source-image:
      url: https://www.solidso.com/assets/img/flathub/drawing.png
      lang: C
  - caption:
      C: Sheet metal with its flat pattern
    thumbnails: []
    source-image:
      url: https://www.solidso.com/assets/img/flathub/sheet-metal.png
      lang: C
  - caption:
      C: An assembly of a sheet metal cover, a bracket and a shaft
    thumbnails: []
    source-image:
      url: https://www.solidso.com/assets/img/flathub/assembly.png
      lang: C
  Releases:
  - version: 2.0.8
    unix-timestamp: 1797724800
    description:
      C: >-
        <p>The AppImage now starts on minimal systems too: it brings the keyboard and pointer libraries of the X11 window system
        along and uses them where the system has none. Its file name no longer contains &quot;linux&quot;.</p>
  - version: 2.0.7
    unix-timestamp: 1797206400
    description:
      C: >-
        <p>SOLIDSO is now also available as an AppImage for any Linux distribution, and it updates itself from solidso.com.
        PDM: after signing in, every vault of the server is listed and another one can be connected or one disconnected; a vault
        the administrator blocked shows &quot;no access&quot; once, and a vault deleted on the server is disconnected while
        its files stay. The authenticator code for the master key is only asked when two-factor sign-in is set up.</p>
  - version: 2.0.6
    unix-timestamp: 1797033600
    description:
      C: >-
        <p>Text copied in other programs now pastes into every text field, including the PDM connection and the licence code.
        PDM: the sign-in is kept between starts (with PDM server 1.03), Open starts in the vault&apos;s working folder, and
        an administrator can lift a lock. In Flatpak, passwords are kept through the Secret portal. Fixes for saving on network
        drives, IGES import, sheet metal cuts and hidden lines in drawings.</p>
  - version: 2.0.5
    unix-timestamp: 1796774400
    description:
      C: >-
        <p>Store packages: in Flatpak and Snap the update notice points to the software manager, and settings of an existing
        .deb installation are taken over. Title block: an empty second drawing title no longer leaves a dash behind, and a drawing
        keeps the drawing number entered in the part.</p>
  - version: 2.0.4
    unix-timestamp: 1796688000
    description:
      C: >-
        <p>New 3D PRINT tab with export, printable threads, fit helpers and printability checks; PDM tab for SOLIDSO+.</p>
  ContentRating:
    oars-1.1: {}
---
