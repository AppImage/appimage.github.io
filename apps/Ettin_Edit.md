---
layout: app

permalink: /Ettin_Edit/
description: "Fast text and code editor inspired by Notepad++"
license: "MIT"

icons:
  - Ettin_Edit/icons/scalable/ettin-edit.svg
screenshots:
- https://raw.githubusercontent.com/Tharkis/Ettin-Edit/main/docs/screenshots/dark.png

authors:
  - name: "Tharkis"
    url: "https://github.com/Tharkis"

links:
  - type: GitHub
    url: Tharkis/Ettin-Edit
  - type: Download
    url: https://github.com/Tharkis/Ettin-Edit/releases

desktop:
  Desktop Entry:
    Type: Application
    Name: Ettin Edit
    GenericName: Text Editor
    Comment: Edit text and source code files
    Exec: ettin-edit %F
    Icon: ettin-edit
    Terminal: false
    Categories: Utility
    MimeType: text/plain
    StartupWMClass: ettin-edit
    Keywords: text
    X-AppImage-Version: 2.9.0
  AppImageHub:
    X-AppImage-UpdateInformation: gh-releases-zsync|Tharkis|Ettin-Edit|latest|ettin-edit-*-x86_64.AppImage.zsync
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
  ID: io.github.tharkis.EttinEdit
  Name:
    C: Ettin Edit
  Summary:
    C: Fast text and code editor inspired by Notepad++
  Description:
    C: >-
      <p>Ettin Edit is a modern, cross-platform text and code editor. It opens
            large files quickly and carries built-in versions of the Notepad++
            plugins people install first.</p>
      <ul>
        <li>Tabs, split view and a customisable tabbed toolbar</li>
        <li>Syntax highlighting, folding and completion for many languages</li>
        <li>Multiple carets, column editing, macros and powerful search</li>
        <li>Compare two files side by side</li>
        <li>CsvQuery: run SQL over CSV files</li>
        <li>JSON, JavaScript, XML, MIME and HL7 tools</li>
        <li>Dark and light themes, and plugins written in Python or JavaScript</li>
      </ul>
  ProjectLicense: MIT
  Categories:
  - Utility
  - TextEditor
  - Development
  Keywords:
    C:
    - text
    - editor
    - code
    - notepad
  Url:
    homepage: https://github.com/Tharkis/Ettin-Edit
    bugtracker: https://github.com/Tharkis/Ettin-Edit/issues
    help: https://tharkis.github.io/Ettin-Edit/
    translate: https://tharkis.github.io/Ettin-Edit/translations.html
  Launchable:
    desktop-id:
    - io.github.tharkis.EttinEdit.desktop
  Provides:
    binaries:
    - ettin-edit
  Screenshots:
  - default: true
    caption:
      C: Ettin Edit with the dark theme
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/Tharkis/Ettin-Edit/main/docs/screenshots/dark.png
      lang: C
  - caption:
      C: Ettin Edit with the light theme
    thumbnails: []
    source-image:
      url: https://raw.githubusercontent.com/Tharkis/Ettin-Edit/main/docs/screenshots/light.png
      lang: C
  Releases:
  - version: 2.9.0
    unix-timestamp: 1797465600
    description:
      C: >-
        <p>Viewers that open by themselves, and languages within reach.</p>
  
        <ul>
          <li>Markdown Preview, the JSON Tree and the table view open by themselves for Markdown, JSON and CSV or TSV tabs,
        and close on tabs they don&apos;t suit; each can be switched off in Preferences</li>
          <li>Toggle Viewer (Ctrl+Alt+W) opens or closes the viewer for the tab&apos;s language</li>
          <li>Text pasted into an empty tab gets its language, and JSON or XML on one line is formatted</li>
          <li>Formatting JSON or XML sets the tab&apos;s language, and Show as Table is in the View and right-click menus</li>
          <li>Pinned and recent languages at the top of the language lists, and a language of your choice for new tabs</li>
        </ul>
  - version: 2.8.3
    unix-timestamp: 1797379200
    description:
      C: >-
        <p>A Windows Explorer menu entry, menus that follow the pointer, and an AppImage that runs on more Linux systems.</p>
  
        <ul>
          <li>Windows: Preferences, General, Windows Explorer adds &quot;Edit with Ettin Edit&quot; to files and &quot;Open
        with Ettin Edit&quot; to folders for your account, without administrator rights; a folder opens as the workspace</li>
          <li>Once a menu in the menu bar is open, pointing at another menu title opens that menu</li>
          <li>The AppImage brings its own keyboard library (libxkbcommon), so it starts on systems that don&apos;t have libxkbcommon-x11
        installed instead of closing at once</li>
          <li>The Linux builds need glibc 2.35 or newer (Ubuntu 22.04, Debian 12, openSUSE Leap 15.6 and later)</li>
        </ul>
  - version: 2.8.2
    unix-timestamp: 1795046400
    description:
      C: >-
        <p>The window&apos;s title bar now matches other apps on GNOME.</p>
  
        <ul>
          <li>On Wayland desktops that leave the title bar to the app, such as GNOME, Ettin Edit draws a GNOME-style title bar
        with the window title and round buttons, light or dark to follow your desktop, instead of a plain grey strip</li>
          <li>KDE Plasma, X11 sessions and Windows keep the title bar the desktop draws</li>
        </ul>
  - version: 2.8.1
    unix-timestamp: 1794528000
    description:
      C: >-
        <p>Bangla, Hindi, Tamil, Thai and other scripts now show as text
                instead of boxes.</p>
        <ul>
          <li>Ettin Edit finds a font on your system for each script its own fonts don&apos;t cover: the Indian scripts, Sinhala,
        Thai, Lao, Khmer, Myanmar, Tibetan, Ethiopic, Armenian and Georgian, as well as Chinese, Japanese and Korean</li>
          <li>Letters that join, such as Bangla conjuncts and vowel signs, are drawn joined</li>
        </ul>
  - version: 2.8.0
    unix-timestamp: 1794528000
    description:
      C: >-
        <p>Tables read nested data and HL7: pick the rows out of a JSON or
                XML tree, read HL7 v2 lab results one row per result, and write
                nested JSON, YAML, XML or HL7 messages.</p>
        <ul>
          <li>JSON and XML exports open as tables, with the rows at a path you pick from a list and the parent&apos;s fields
        copied into each row</li>
          <li>HL7 v2 messages open as tables, one row per message or per segment, with columns named PID.5.1 and the field&apos;s
        meaning on hover</li>
          <li>Explode into Rows gives each item of a list its own row; Flatten Objects turns an object into columns</li>
          <li>Export as nested JSON, YAML, XML with attributes, or HL7 v2 messages from a template</li>
          <li>Made-up sample files to try it on, in samples/tables</li>
        </ul>
  - version: 2.7.0
    unix-timestamp: 1794528000
    description:
      C: >-
        <p>Tables: open a workbook, a CSV or a JSON export as a table and
                reshape it step by step for another system.</p>
        <ul>
          <li>Excel and OpenDocument workbooks open straight into a table tab; any CSV or JSON tab shows as a table with Ctrl+Alt+T</li>
          <li>Typed columns, dates read by pattern such as DD/MM/YYYY, and values that don&apos;t fit marked in red</li>
          <li>Rename, reorder and remove columns, replace and tidy values, filter, sort and remove duplicates, each a step you
        can switch off or change</li>
          <li>Export as CSV, Excel .xlsx, JSON, JSON Lines or Markdown, to a new tab, a file or the clipboard</li>
          <li>Save the steps as a recipe and run it from the command line, with --out for a file</li>
        </ul>
  - version: 2.6.0
    unix-timestamp: 1794441600
    description:
      C: >-
        <p>Columns and fields: pull matches out of text, line up columns, pick
                and sort fields, join lines into a quoted list, escape strings and
                convert Unix times.</p>
        <ul>
          <li>Transform &gt; Columns and Fields: Extract Matches, Align Columns, Select Fields, Sort Lines by Field, Split Lines
        At and Join Lines With, all with a live preview</li>
          <li>Escape and unescape strings for JSON, C, SQL, regular expressions, the shell and CSV; Unix times to ISO 8601 dates
        and back</li>
          <li>Sort lines naturally, so file2 comes before file10</li>
          <li>Two-key chord shortcuts such as Ctrl+K S, in both keymaps</li>
          <li>Preferences, the Recipes window and the Transform dialogs can be resized; the Recipes window can fill the main
        window</li>
          <li>A setting to stop the Markdown preview loading images from the web</li>
          <li>Plugin folders added or removed while Ettin Edit runs are picked up, and Define Language can colour numbers after
        a letter (G-code X10)</li>
        </ul>
  - version: 2.5.0
    unix-timestamp: 1794355200
    description:
      C: >-
        <p>Themes and languages: change a theme&apos;s colours by name and define a
                simple language in a form, without TextMate scopes or JSON.</p>
        <ul>
          <li>Theme Colours has a Simple view: Comments, Strings, Keywords and seven more named colours that apply to every
        language</li>
          <li>What colours this? shows which colour and rule colour a word, in the preview or the editor</li>
          <li>Themes can set the tab strip, panels, status bar and ribbon colours</li>
          <li>Every rule of the built-in themes has a name</li>
          <li>Language &gt; Define Language: a form with a live preview that writes a .lang.json file</li>
        </ul>
  - version: 2.4.1
    unix-timestamp: 1794355200
    description:
      C: >-
        <p>Opening a file while Ettin Edit is running brings its window to the
                front again, also when it was minimized.</p>
        <ul>
          <li>Windows: a minimized window is restored and comes to the front</li>
          <li>Linux: the window is activated on X11, and on Wayland with the launcher&apos;s activation token</li>
          <li>Starting Ettin Edit again with no file also brings the window forward</li>
        </ul>
  - version: 2.4.0
    unix-timestamp: 1794268800
    description:
      C: >-
        <p>Settings in one place: a Preferences window you can search, changes
                that apply at once, settings files that reload themselves, and an easy
                move to another computer.</p>
        <ul>
          <li>Preferences has a search box and new Appearance, Languages and Transform sections</li>
          <li>Every settings window applies changes at once and has Undo Changes</li>
          <li>Follow the desktop&apos;s light or dark mode, and set the interface size</li>
          <li>Per-language indentation, and files keep the indentation they already use</li>
          <li>Settings, themes, languages, translations and recipes reload when you save them</li>
          <li>Settings &gt; Export Settings and Import Settings move everything in one file</li>
          <li>A VS Code style keymap in the Shortcut Mapper</li>
        </ul>
  - version: 2.3.0
    unix-timestamp: 1794268800
    description:
      C: >-
        <p>Plugins as transforms: plugins can add transforms that work just
                like the built-in ones, and Markdown Preview is built in.</p>
        <ul>
          <li>View &gt; Markdown Preview (Ctrl+Shift+M) works without any plugin or Python</li>
          <li>Plugin transforms appear in Transform &gt; Plugin Transforms, the command palette and recipes, with options, a
        preview and one undo step</li>
          <li>Recipes with plugin transforms run from the command line too</li>
          <li>Plugins get settings with an Options form, text marks, status bar items and pick-from-a-list</li>
          <li>Plugins &gt; New Plugin writes a working plugin and reloads it as you save</li>
          <li>Copy Command ID in the command palette and Shortcut Mapper</li>
        </ul>
  - version: 2.2.0
    unix-timestamp: 1794268800
    description:
      C: >-
        <p>Try before you apply: see what a transform will do before it
                changes your text, and send the result somewhere safe.</p>
        <ul>
          <li>Keep or Remove Matching Lines marks kept lines green and removed lines red as you type</li>
          <li>Filter Through Command, Prefix and Suffix, Number Lines and Reflow show Input and Output panes</li>
          <li>Send a result to this tab, a new tab or the clipboard</li>
          <li>Suggestions for the file you open, such as Format for one-line JSON</li>
          <li>Recipe preview after any step, on the tab or on saved sample text</li>
          <li>A Welcome tab, and What&apos;s new after each update</li>
        </ul>
  - version: 2.1.1
    unix-timestamp: 1794268800
    description:
      C: >-
        <p>Fixes a flicker on Windows when Ettin Edit starts with the window
                maximized: the window now appears once, already maximized.
                Un-maximizing it afterwards gives the first-launch size instead of a
                window as big as the screen.</p>
  - version: 2.1.0
    unix-timestamp: 1794268800
    description:
      C: >-
        <p>Transform first: everything that changes text is in one Transform
                menu, grouped the same way as the recipe window&apos;s Add Step, and Tools
                keeps the tools that only look at text. There are 11 menus instead of
                13 (Theme is under View, Macros under Transform). The right-click menu
                offers what fits the selection or the file, the toolbar&apos;s Home tab
                puts transforms first with Format, Convert to, Recipes and Case
                drop-downs, Help moves to a ? button, and a simplified one-row toolbar
                is one click away. A macro made of transforms can be saved as a
                recipe, and macros record typing again.</p>
  - version: 2.0.2
    unix-timestamp: 1794268800
    description:
      C: >-
        <p>Find it faster: Transform, Convert to has one entry per format and
                works out what the text is in now, with Read as to choose it
                yourself. The command palette lists recent commands first, ranks
                names that start with what you type above the rest, and lists every
                recipe and plugin command. Recipes keep their shortcuts and toolbar
                buttons when renamed, and the Recipes window has a Shortcut field, a
                search box in Add Step and labelled buttons.</p>
  - version: 2.0.1
    unix-timestamp: 1794268800
    description:
      C: >-
        <p>Fit and finish: the toolbar shrinks its groups to fit a narrow
                window instead of scrolling, with a » menu for groups that still don&apos;t
                fit, and the window opens at a size that suits the screen. Screen
                readers can name every button, including icon-only ones. Theme
                Colours asks before throwing away unsaved changes. Manage Plugins
                lists each plugin&apos;s commands and shortcuts and has a search box. XML
                Pretty Print is now called Format XML.</p>
  - version: 2.0.0
    unix-timestamp: 1792368000
    description:
      C: >-
        <p>Recipes: save a list of Transform steps (find and replace, line
                tools, case, conversions, encodings, JSON and XML formatting and shell
                commands) under a name and run it again on a selection, on every open
                tab or from the command line. Build recipes with a live before and
                after preview, or record one by doing the job once. Recipes are JSON
                files that can be shared.</p>
  - version: 1.9.5
    unix-timestamp: 1792368000
    description:
      C: >-
        <p>A new Transform menu for turning text into other text: filter it
                through any shell command, keep or remove matching lines, count
                distinct lines, number lines, reflow paragraphs, convert identifiers
                to camelCase or snake_case, convert between JSON, YAML, TOML, XML,
                CSV and Markdown tables, and work out hashes, hex and JWT contents.</p>
  - version: 1.9.1
    unix-timestamp: 1792281600
    description:
      C: >-
        <p>New AppImage, Flatpak and RPM (Fedora, openSUSE) downloads, each
                with the licence, website and release notes software centres show.
                The Flatpak and RPM add Ettin Edit&apos;s own repositories, so software
                updaters keep them up to date, and the Debian repository now carries
                the app details that software centres read.</p>
  - version: 1.9.0
    unix-timestamp: 1792108800
    description:
      C: >-
        <p>Markdown Preview shows images and scrolls along with the text. Hex
                View can change any byte in any encoding, and binary files, even
                several gigabytes, open straight into it.</p>
  - version: 1.8.0
    unix-timestamp: 1792108800
    description:
      C: >-
        <p>Word wrap keeps up with window resizing on very large files: only
                lines too long for the new width are wrapped again, the visible ones
                first, and the line at the top of the view stays put.</p>
  - version: 1.7.0
    unix-timestamp: 1792108800
    description:
      C: >-
        <p>Ettin Edit updates itself: Check for Updates downloads the new
                version, checks it against GitHub&apos;s checksum and installs it, then
                offers a restart. The Help commands are now on the toolbar&apos;s Home tab,
                so they can be reached while the menu bar is hidden.</p>
  - version: 1.6.1
    unix-timestamp: 1792108800
    description:
      C: >-
        <p>Find and Replace fixes: \r and \r\n now find line breaks in regular
                expressions, matches on a line break are highlighted, and \r in a
                regular-expression replacement inserts a line break.</p>
  - version: 1.6.0
    unix-timestamp: 1792108800
    description:
      C: >-
        <p>A tidier window: hide the menu bar (View &gt; Menu Bar or Ctrl+M; tap
                Alt to show it for a moment) as well as the toolbar, and the app icon
                is gone from the menu bar.</p>
  - version: 1.5.0
    unix-timestamp: 1792108800
    description:
      C: >-
        <p>A hex view that edits a file&apos;s bytes, a character panel with every
                Unicode name, Column Mode, an extended search mode for \n, \t and \xNN,
                Show All Characters with labels for invisible characters, and a live
                Markdown Preview sample plugin.</p>
  - version: 1.4.0
    unix-timestamp: 1792108800
    description:
      C: >-
        <p>Software centres now show Ettin Edit&apos;s licence, release notes and age
                rating, and the .deb adds the Ettin Edit package repository so your
                software updater keeps it up to date.</p>
  - version: 1.3.0
    unix-timestamp: 1792108800
    description:
      C: >-
        <p>A customisable tabbed toolbar (ribbon) under the menu bar.</p>
  - version: 1.2.0
    unix-timestamp: 1792022400
    description:
      C: >-
        <p>German, French and Spanish translations, and a user manual (Help &gt; User Manual).</p>
  - version: 1.1.0
    unix-timestamp: 1792022400
    description:
      C: >-
        <p>Syntax-aware code folding, keyword completion and parameter hints.</p>
  - version: 1.0.0
    unix-timestamp: 1792022400
    description:
      C: >-
        <p>Preferences, shortcut mapper, theme editor, function list, folder panel,
                plugin manager, and installers for Windows and Debian.</p>
  ContentRating:
    oars-1.1: {}
---
