---
layout: app

permalink: /lobole/
description: "Parametric B-Rep CAD for parts, assemblies, drawings, and simulation"
license: "AGPL-3.0-or-later"

icons:
  - lobole/icons/scalable/org.lobole.Lobole.svg

screenshots:
  - lobole/screenshot.png

authors:
  - name: "eliasaronson"
    url: "https://github.com/eliasaronson"

links:
  - type: GitHub
    url: eliasaronson/lobole
  - type: Download
    url: https://github.com/eliasaronson/lobole/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Loböle
    GenericName: Parametric CAD
    Comment: Create parametric 3D parts, assemblies, drawings, and simulations
    Exec: lobole %f
    Icon: org.lobole.Lobole
    Terminal: false
    Categories: Graphics
    Keywords: CAD
    StartupNotify: true
    X-AppImage-Version: 0.4.0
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
    X-AppImage-Payload-License: AGPL-3.0

appdata:
  Type: desktop-application
  ID: org.lobole.Lobole
  Name:
    C: Loböle
  Summary:
    C: Parametric B-Rep CAD for parts, assemblies, drawings, and simulation
  Description:
    C: >-
      <p>Loböle is an open-source parametric 3D CAD application built around a
            deterministic, scriptable document model. Create constrained sketches,
            solid features, assemblies, drawings, configurations, and FEM studies.</p>
      <p>Projects use a diffable format with checkpoints and Git-backed history,
            while the same command layer is available to the GUI, Python, and MCP
            automation clients.</p>
  ProjectLicense: AGPL-3.0-or-later
  Url:
    homepage: https://github.com/eliasaronson/lobole
    bugtracker: https://github.com/eliasaronson/lobole/issues
  Launchable:
    desktop-id:
    - org.lobole.Lobole.desktop
  Releases:
  - version: 0.4.0
    unix-timestamp: 1796774400
    description:
      C: >-
        <p>Tube frames with beam studies, shell studies, and hoses and cables routed between parts. Snap-fit hooks sized from
        what the print allows. Parts that know whether they are bought or made, and what holds each one in an assembly.</p>
  
        <ul>
          <li>Snap hooks: a SnapHook feature sized from its catch and the strain its print allows, with a Snap hook tool. A
        printed coupon measures the strain a hook survives and keeps it in the print profile. A hook&apos;s nose through the
        part it catches is a designed overlap, relieved and listed, and check_print judges what is meant to bend by how it lies
        to the layers</li>
          <li>Tube frames: copes and paths make a joint graph that check_frame reads, reporting a crowded node with no member
        running through it and a coped end past its node. Two tube ends that meet on a tube running through the node are each
        coped to it</li>
          <li>Beam studies of tube frames: point loads, supports per load case, signed axial forces and each member&apos;s true
        combined stress, drawn on the tubes, solved in the app or on CalculiX&apos;s beams, and written as VTU</li>
          <li>Shell studies on real parts: walls measured across, shells tied to each other and to solids, laminated shells,
        and sandwich cores with their shear and their faces&apos; wrinkling. A factor of safety and a failure index say where
        they are read</li>
          <li>A study estimates its mesh and its solve before meshing and refuses what the machine cannot hold. A static result
        reads strain, which a requirement can hold, and each mode states its effective mass</li>
          <li>Routes: hoses and cables run between parts, rigid or flexible, branching as a tree. A cable carries its wires,
        sized, bent and weighed as their bundle, and the BOM reads their lengths. A route can be kept clear of its neighbours,
        also over a motion study, and is checked for reach and bend radius</li>
          <li>The Route command: drag from port to port, drop clips, move via points and watch the run re-route live, with a
        routes panel. A harness is drawn flat at true length with its wire table</li>
          <li>Mirrored occurrences and sub-assemblies: the part&apos;s opposite hand, placed, drawn, picked, listed and exported</li>
          <li>Joints are mates that hold rather than drive. The Joint tool joins two parts where they touch, and Check attachment
        says what holds each part to the ground</li>
          <li>Every part says whether it is bought or made, saved with the part and shown on every BOM row. An occurrence can
        stay out of the BOM while it still weighs, a body&apos;s mass override is honoured by every mass report, and a laid-up
        part is weighed by its laminate</li>
          <li>Standard parts: rod ends, spherical plain bearings, bearings up to 100 mm bore, ISO 7040 and ISO 7042 lock nuts,
        and ISO 4014 bolts threaded over their last length only. A thread engages only a thread of its own hand</li>
          <li>Materials: 7075-T6 aluminium, AISI 4130 steel tube, Ti-6Al-4V, polycarbonate, FR4 and EPP foam, with stock sheet
        of 3.2 mm and plate from 6 to 12 mm. Generic titanium is now CP Grade 2 throughout</li>
          <li>Drawings: weld notes from an assembly&apos;s weld joints, also on exploded views, and four more ISO 2553 welds</li>
          <li>Phone photos of an object on a printed sheet become a reference mesh at its true size</li>
          <li>CAM: the surface passes cut a mesh body</li>
          <li>Sketch: the grid thins as it crowds, projecting a curved face draws its outline, a dragged point snaps and keeps
        what it snapped to, and a spline whose end lies on a circle, arc or line can be tangent to it</li>
          <li>A face picked into a fillet or chamfer stands for its edges, and a blend nothing builds names the edges that stop
        it</li>
          <li>The part toolbar groups its less used tools into flyouts. The Model tab, and a CAM job&apos;s tree, are leftmost
        in the side panel and in front when opened</li>
          <li>Requirements: flexure, motion, minimum radius and containment measures, an insertion along an axis for parts no
        mate joins, and sides named inside sub-assemblies</li>
          <li>A section says how big the cut is, mass_properties gives a box along the body&apos;s own axes and the mass inertia,
        and the clash sweep looks inside sub-assemblies and lists each piece of a clash</li>
          <li>export_stl writes an assembly&apos;s placed bodies, an import can be turned about an axis or placed onto a frame,
        and an OBJ&apos;s groups are named by their occurrence path</li>
          <li>The AppImage carries Mesa&apos;s lavapipe, so it starts on a machine with no Vulkan driver</li>
          <li>For agents and scripts: help(&apos;modeling-workflow&apos;) and a design guide, and a measure that only asks whether
        two shapes come within a distance</li>
          <li>Fixed: an assembly&apos;s centre of mass is weighted by mass</li>
          <li>Fixed: an inside corner&apos;s edge can be picked, and a cursor off the window picks nothing</li>
          <li>Fixed: a tangent border between two faces is no longer drawn as an edge</li>
          <li>Fixed: a Sweep of a profile with holes cuts them along its path</li>
          <li>Fixed: a placement set by hand keeps the freedom its mates leave</li>
          <li>Fixed: a closed project&apos;s memory is released</li>
          <li>Fixed: a solve that moves nothing leaves the project saved</li>
          <li>Fixed: starting a new project while dragging a part no longer leaves the viewport&apos;s handles unusable</li>
          <li>Fixed: a pick inside a sub-assembly measures against its own part</li>
          <li>Fixed: an open body is refused a mass instead of given a wrong one</li>
          <li>Fixed: a static or buckling study refuses a piece of its body no support holds</li>
          <li>Fixed: CalculiX no longer gives a wrong answer from a race in its multithreaded solver</li>
          <li>Fixed: exporting glTF, OBJ or PLY no longer leaks memory</li>
          <li>Fixed: the crash handler no longer hangs on a damaged heap</li>
        </ul>
  - version: 0.3.0
    unix-timestamp: 1795478400
    description:
      C: >-
        <p>A macOS app. Simulations are documents of their own, with new supports and loads. Scans can be compared, aligned
        and traced into sketches. Fillets and chamfers that do not fit say the size that does.</p>
  
        <ul>
          <li>macOS: the app as a .dmg for Apple Silicon Macs on macOS 26 or newer. It is not signed with an Apple certificate,
        so the first start has to be allowed in System Settings, Privacy &amp; Security, Open Anyway</li>
          <li>Simulations are documents with their own tab: a tree of what the simulation holds, the tools on the toolbar, and
        the mesh as a step you can look at and check before solving. Studies in older parts and assemblies move into a simulation
        when the file is opened</li>
          <li>New supports: rollers, held directions and cylindrical supports. New loads: bearing loads. Free-free modal studies,
        study sweeps over a variable, a study&apos;s own material, result fields and VTU export</li>
          <li>A fillet or chamfer that does not fit says the size that does, with a button under it to use that size. A Shell
        whose wall cannot be built says the wall that can</li>
          <li>A fillet or chamfer beside faces that an earlier feature left split now builds</li>
          <li>A fillet or chamfer that runs on past a crease nobody picked builds and says so, naming the edge</li>
          <li>Sheet metal: a Fold turns the sheet on one side of a line drawn on a panel</li>
          <li>Sketch: fillet any corner, including on ellipses and splines. Split lines, arcs, circles, ellipses and splines
        into pieces that stay one curve. Splines carry their own knots, and a spline cut in two stays smooth across the cut.
        A midpoint line is drawn from its middle. The sketch toolbar fits one row</li>
          <li>Scans: Compare to scan shows how far a body is from a scan as a colour map, Best fit lays a scan onto a body,
        and a torus can be fitted and recognised</li>
          <li>A section of a scan traces into real lines and arcs, with the relations and sizes it supports offered for you
        to accept</li>
          <li>Fillet, Chamfer and Thread take their size from a scan when you pick a scanned round, chamfer or thread</li>
          <li>Volumes and masses are computed face by face and say when they are uncertain</li>
          <li>Assemblies: mate limits. Drags stop at them, and a motion study can prove a whole range is clear</li>
          <li>Variables: an assembly&apos;s numbers, a CAM job&apos;s, a drawing&apos;s, and a part&apos;s rules, tolerances
        and gaps can be expressions</li>
          <li>Unsaved work is found again after the app is stopped, and lists only what you worked on in a window</li>
          <li>Every imported body is checked: one that came in open says so in the viewport and on its row</li>
          <li>Where the graphics driver will not start and Mesa&apos;s lavapipe is installed, the app restarts on software rendering
        and says so. The AppImage carries a Vulkan loader for systems that have none</li>
          <li>For agents and scripts: a batch can state what it expects to build, drawings have dry runs, help() serves the
        documents and worked examples, and add_feature follows a face name read before a later feature changed it</li>
          <li>Fixed: a sweep mitres a sharp corner of its path, and three chamfers meeting at a corner are mitred</li>
          <li>Fixed: a cut 0.001 mm deep is kept instead of dropped</li>
          <li>Fixed: a modelled thread in a hole smaller than its minor diameter is refused</li>
          <li>Fixed: a fillet whose result is a valid but wrong body is refused instead of accepted</li>
          <li>Fixed: a fillet larger than the tightest bend of the edge it follows is refused without a long wait</li>
          <li>Fixed: a dimensioned line in a held sketch can be dragged, and a drag no longer gives up a constraint</li>
          <li>Fixed: Escape finishes a spline with the poles placed</li>
          <li>Fixed: a constraint badge that acts at a point is drawn at that point, and a construction line on a datum axis
        reads as its own line</li>
          <li>Fixed: stress where two materials meet is each material&apos;s own</li>
          <li>Fixed: a mesh refinement no longer stops while its result is still improving, and a face takes one refinement</li>
          <li>Fixed: duplicating a CAM job tab copies the job</li>
          <li>Fixed: a ball-nose tool rounds an edge wider than itself</li>
          <li>Fixed: renaming or deleting a variable reaches every simulation that uses it, and deleting one a configuration
        reads is refused</li>
          <li>Fixed: a file with an expression that does not parse still opens</li>
          <li>Fixed: a repeat mass properties call on an unchanged part is immediate instead of taking seconds</li>
          <li>Fixed: a countersunk hole in an imported STL is recognised as a cone</li>
          <li>Fixed: a file listing a study&apos;s load case, participant or held direction twice is refused instead of silently
        trimmed</li>
          <li>Fixed: memory is no longer lost each time a sketch is solved again or a simulation runs on the GPU</li>
        </ul>
  - version: 0.2.1
    unix-timestamp: 1794960000
    description:
      C: >-
        <p>The AppImage runs on more Linux distributions, and the app starts on graphics hardware without ray tracing.</p>
  
        <ul>
          <li>The GUI AppImage runs on glibc 2.35 or newer: Ubuntu 22.04, Debian 12, Fedora 36 and later</li>
          <li>The app no longer fails to start with &quot;could not create the graphics device&quot; on a GPU or driver without
        ray tracing</li>
        </ul>
  - version: 0.2.0
    unix-timestamp: 1793318400
    description:
      C: >-
        <p>Simulation past linear static: buckling, thermal, large deformation, contact and plasticity. Scans and meshes you
        can work with as they are.</p>
  
        <ul>
          <li>Buckling studies: the load factor at which a part loses stability, and its shape, with one governing factor that
        also accounts for yield, layer strength and how sensitive a curved wall is to imperfections</li>
          <li>Thermal studies: a part&apos;s temperature from fixed temperatures, heat flows and convection, and the stress
        a temperature change causes in a part or across an assembly</li>
          <li>Studies can be solved on CalculiX, which the Linux AppImage and the Flatpak now include. On Windows, install it
        and point Preferences, Simulation at it</li>
          <li>Large deformation and snap-through: an arch or a curved wall pressed across its curve reports the load it snaps
        at, which a linear study cannot see</li>
          <li>Contact: a part resting on the ground or on another part, with friction, reports the contact area, force and pressure</li>
          <li>Plasticity: steel yields and hardens, a part reports its plastic strain and the shape it keeps after unloading,
        and an overload reports its collapse load</li>
          <li>Static studies refine the mesh around the highest stress until it settles, and say whether it did. A stress peak
        right at a support&apos;s edge, which grows as the mesh gets finer, is flagged and read a short distance away instead</li>
          <li>Pin supports that only push where the part presses on the pin, with each support&apos;s reaction moment</li>
          <li>Every material&apos;s numbers are cited to their source, with conductivity, expansion and a service temperature.
        Stainless 1.4301 and a thermostatic bimetal strip are new, and brass loses its uncited yield strength. Generic aluminium
        is gone, because its strength and conductivity depend on the alloy: a project naming it is refused on open, naming 6061-T6
        and 6082-T6 to choose from</li>
          <li>Meshes can be kept as meshes: an STL, OBJ, PLY or glTF imports as a mesh body you can measure, section, check
        for printing and export. Auto chooses between that and rebuilding the true faces</li>
          <li>Imported STLs of mechanical parts are recognised: holes, flats, cones and spheres become true faces, so a hole
        has a diameter and an axis, and mates on them survive a reimport</li>
          <li>Scans can be placed: an import takes a position, rotation and scale, and the Align tool sets a scan on its floor
        and centres it</li>
          <li>Fit a plane, cylinder, cone or sphere to a scan where you click, robust to noise and lumps. A datum plane or axis
        made from a fit refits when the scan is replaced, and parts can be mated to it and sketches drawn on it</li>
          <li>The Cradle tool cuts a holder shaped to a scan, and booleans take a mesh as the tool</li>
          <li>A section of a body can become a sketch, refitted every time the model rebuilds</li>
          <li>Every import runs in the background with progress and cancel, and heavy features build without freezing the window,
        with one cancel rule for all of them</li>
          <li>Disc cams: a CamProfile feature cuts a cam from a follower&apos;s motion, a contact relation drives the follower
        from the cam&apos;s shape, and a check reports whether the follower stays on its cam and the forces involved</li>
          <li>Drawings can show an assembly&apos;s exploded view, and the bill of materials gives printed parts their printed
        weight</li>
          <li>Projects are saved as .lob. Older .dsgn projects open and save as the .lob beside them</li>
          <li>The MCP workflow asks an agent to run static and buckling studies on any part that carries a load before calling
        it done</li>
          <li>Fixed: steel&apos;s stiffness is 210 GPa, as Eurocode 3 gives it, instead of 200 GPa. Steel parts deflect about
        5 % less than before</li>
          <li>Fixed: a slow-converging solve is no longer reported as an unconstrained model, and a model that really is unconstrained
        names the motion it is free in</li>
          <li>Fixed: a study run directly uses the GPU solver as a background run does, and a GPU failure is reported instead
        of hidden</li>
          <li>Fixed: a load set by a variable shows its value in the panel and on the label, instead of 0 N</li>
          <li>Fixed: a part held by contact alone is no longer refused because the contact&apos;s stabilising springs were too
        stiff for it</li>
          <li>Fixed: refining a face no longer produces false stress peaks or fails at fine sizes</li>
          <li>Fixed: an ASCII STL or OBJ written with whole-number coordinates is read at its real precision, so it is recognised
        and rebuilt correctly</li>
          <li>Fixed: the bounding box in the project state is the measured one, instead of a box several times a curved part&apos;s
        size</li>
          <li>Fixed: the print check measures a long bridge on an imported STL as one span, instead of passing it triangle by
        triangle</li>
          <li>Fixed: a measured box hugs a part cut by a sphere</li>
          <li>Fixed: a small sphere cut beside a fillet on a revolved part no longer leaves a stray face</li>
          <li>Fixed: Check geometry reports open edges, and no longer counts the seam where two tangent cylinders are joined
        as one</li>
          <li>Fixed: an edge between two named faces keeps the same name from one rebuild to the next, so a fillet on it does
        not move</li>
          <li>Fixed: an extrusion of a single closed spline has the right volume</li>
          <li>Fixed: Python type checkers before mypy 2.1 accept a CamProfile spec</li>
          <li>Fixed: an imported STL is sewn into a solid when it is closed</li>
          <li>Fixed: a sketch projection of an imported edge follows its geometry when the import changes, and a mate on an
        imported face follows it when the faces are renumbered</li>
          <li>Fixed: a damaged geometry file is refused before anything is read from it</li>
          <li>Fixed: Fit view frames a part tightly</li>
          <li>Fixed: the MCP server works with the current MCP SDK</li>
          <li>Fixed: on Wayland, starting on a port already in use no longer crashes, and the app keeps answering remote requests
        while minimised</li>
          <li>Fixed: curves and cam sections are drawn within their tolerance with older OpenCASCADE versions (Ubuntu 24.04)</li>
        </ul>
  - version: 0.1.5
    unix-timestamp: 1792972800
    description:
      C: >-
        <p>Edit faces directly, share sketches between parts, and import more formats.</p>
  
        <ul>
          <li>Direct edits: delete, offset, move and replace faces on any body, including imported ones, from the new Direct
        edit toolbar group. An edit that cannot be built is refused and names the faces it could not handle</li>
          <li>Copy a sketch into another part, optionally linked so it follows the original</li>
          <li>Import IGES and OBJ, choose the up axis when importing, and bring DXF or SVG drawings into a sketch</li>
          <li>Sketching: G2 curvature and arc-length constraints, rescaling a sketch by its first dimension, open-end markers,
        trimming along a path, and typing name = value into a dimension to make a variable that drives it</li>
          <li>Requirements can be written as expressions, and a design sweep checks them across a range of values</li>
          <li>Mouse navigation can be set up in Preferences, Navigation, with presets for other CAD programs</li>
          <li>Fillet, Chamfer, Shell and the other creation tools size their defaults from the part in front of them</li>
          <li>When the graphics device is lost the app rebuilds it and carries on, and when the renderer cannot start it says
        why</li>
          <li>Fixed: large projects stuttered every few seconds, most noticeably on Windows</li>
          <li>Fixed: on Windows, a crash inside a system library on a background thread left no crash report, and the newest
        crash report could be the one cleaned away</li>
          <li>Fixed: a fillet or chamfer on a rounded face&apos;s edge could pick a different edge after the file was reopened</li>
          <li>Fixed: a fillet that could hang, a Shell that could give different results on different runs, and face moves that
        could take over a minute before giving up</li>
          <li>Fixed: files with missing or damaged values are refused with the file and the value named, instead of opening
        with the value quietly dropped</li>
          <li>Fixed: two running copies of the app no longer share one unsaved-work slot</li>
          <li>Fixed: the sheet-metal flat pattern exported to DXF now cuts the whole blank</li>
          <li>Fixed: placing a fastener, bearing or retaining ring is a single undo step</li>
          <li>Fixed: building on Ubuntu 24.04 and 26.04</li>
        </ul>
  - version: 0.1.4
    unix-timestamp: 1792627200
    description:
      C: >-
        <p>Keep the dimension you just added.</p>
  
        <ul>
          <li>Dimensioning something the sketch already fixes names the dimension in the way and offers to use the new one instead,
        in one undo step</li>
          <li>A dimension&apos;s right-click menu has Delete</li>
        </ul>
  - version: 0.1.3
    unix-timestamp: 1792627200
    description:
      C: >-
        <p>Windows: the app starts when installed.</p>
  
        <ul>
          <li>The window no longer closes at start when the app is installed in its default folder, C:\Program Files\Loböle,
        or any other path with a non-ASCII character</li>
        </ul>
  - version: 0.1.2
    unix-timestamp: 1792540800
    description:
      C: >-
        <p>The MCP server starts the AppImage by itself.</p>
  
        <ul>
          <li>With nothing running, the MCP server now attaches to an app it started through an AppImage or a Flatpak, instead
        of giving up after a minute</li>
        </ul>
  - version: 0.1.1
    unix-timestamp: 1792540800
    description:
      C: >-
        <p>The full application as an AppImage for most Linux distributions.</p>
  
        <ul>
          <li>A GUI AppImage for any distribution with glibc 2.39 or newer: Ubuntu 24.04, Debian 13, Fedora 40 and later</li>
        </ul>
  - version: 0.1.0
    unix-timestamp: 1792454400
    description:
      C: >-
        <p>The first public release.</p>
  
        <ul>
          <li>Parametric parts: constrained sketches, solid, sheet-metal and tube features, driven by variables and expressions</li>
          <li>Assemblies with mates, motion studies and an exploded bill of materials</li>
          <li>Drawings exported to SVG and PDF</li>
          <li>FEM studies and topology optimisation</li>
          <li>CAM: milling toolpaths, simulation and G-code, including a fourth axis</li>
          <li>Git-backed history, checkpoints and merges of a diffable project format</li>
          <li>A JSON-RPC interface with a Python SDK and an MCP server, the same command layer the GUI uses</li>
        </ul>
  ContentRating:
    oars-1.1: {}
---
