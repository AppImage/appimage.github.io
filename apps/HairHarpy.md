---
layout: app

permalink: /HairHarpy/
description: "Model stylized hair with clean topology"
license: "LicenseRef-proprietary=https://github.com/Rackta/HairHarpy/blob/main/LICENSE.md"

icons:
  - HairHarpy/icons/256x256/hairharpy.png
screenshots:
- https://raw.githubusercontent.com/Rackta/HairHarpy/main/installer/linux/screenshot.png

authors:
  - name: "Rackta"
    url: "https://github.com/Rackta"

links:
  - type: GitHub
    url: Rackta/HairHarpy
  - type: Download
    url: https://github.com/Rackta/HairHarpy/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: HairHarpy
    GenericName: Stylized hair modeller
    Comment: 'Stylized hair for games and animation: hair cards and meshes from curves,
      retopology, UV'
    Exec: HairHarpy %f
    Icon: hairharpy
    Terminal: false
    Categories: Graphics
    MimeType: application/x-hairmesh
    Keywords: hair
    X-AppImage-Version: 2.1.1
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|Rackta|HairHarpy|latest|HairHarpy-*-x86_64.AppImage.zsync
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
  ID: io.github.rackta.HairHarpy
  Name:
    C: HairHarpy
  Summary:
    C: Model stylized hair with clean topology
  Description:
    C: >-
      <p>HairHarpy is a program for modelling voluminous, stylized hairstyles with clean topology. The hair is built from
            curves and surfaces stretched between them; mesh density and edge loops are set by parameters, so a complex
            hairstyle needs no manual geometry editing.</p>
      <p>It has three rooms:</p>
  
      <ul>
        <li>Hair: locks from curves, cocoons, braids, curls, conversion into a welded mesh</li>
        <li>Topology: retopology and modelling over a high-poly model, modifiers, a UV editor</li>
        <li>Paint: painting on the model in layers, baking, PSD exchange with image editors</li>
      </ul>
  
      <p>The program does not connect to the internet. It needs a graphics driver with Vulkan 1.1.</p>
  ProjectLicense: LicenseRef-proprietary=https://github.com/Rackta/HairHarpy/blob/main/LICENSE.md
  Categories:
  - Graphics
  - 3DGraphics
  Keywords:
    C:
    - hair
    - mesh
    - 3D
    - retopology
    - UV
  Url:
    homepage: https://github.com/Rackta/HairHarpy
    bugtracker: https://github.com/Rackta/HairHarpy/issues
  Launchable:
    desktop-id:
    - hairharpy.desktop
  Provides:
    binaries:
    - HairHarpy
  Screenshots:
  - default: true
    caption:
      C: 'The Hair room: cocoons and a lock converted into a mesh'
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/Rackta/HairHarpy/main/installer/linux/screenshot.png
      width: 1440
      height: 810
      lang: C
  Releases:
  - version: 2.0.1
    unix-timestamp: 1795305600
  - version: 2.0.0
    unix-timestamp: 1793577600
  ContentRating:
    oars-1.1: {}
---
