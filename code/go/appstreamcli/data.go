// Code generated from the AppStream v1.2.4 sources and data files. DO NOT EDIT.

package main

import "strings"

type tagInfo struct {
	sev  byte
	expl string
}

var tagData = map[string]tagInfo{
	"type-property-required":                        {'E', "This tag requires a type property."},
	"invalid-child-tag-name":                        {'I', "Tags of this name are not permitted in this section."},
	"metainfo-localized-description-tag":            {'E', "A <description/> tag must not be localized in metainfo files (upstream metadata). Localize the individual paragraphs instead."},
	"catalog-localized-description-section":         {'E', "This element (paragraph, list, etc.) of a <description/> tag must not be localized individually in catalog metadata. Localize the whole <description/> tag instead. The AppStream metadata catalog generator (e.g. `appstream-generator`) will already do the right thing when compiling the data."},
	"description-markup-invalid":                    {'E', "AppStream descriptions support only a limited set of tags to format text: Paragraphs (<p/>), section headings (<heading/>) and lists (<ul/>, <ol/>). This description markup contains an invalid XML tag that would not be rendered correctly in applications supporting the metainfo specification."},
	"description-para-markup-invalid":               {'E', "This description paragraph contains invalid markup. Currently, only <em/> and <code/> are permitted."},
	"description-markup-attribute-invalid":          {'W', "Elements of description markup must not have any attributes set, with the exception of a language property on paragraphs and list items in MetaInfo files. Any other attribute is not permitted and will be removed when the metadata is read."},
	"description-markup-nesting-too-deep":           {'E', "The markup in this description is nested too deeply. Excessively nested markup will be flattened to plain text when the metadata is read."},
	"description-enum-item-invalid":                 {'E', "Enumerations must only have list items (<li/>) as children."},
	"description-enum-group-translated":             {'E', "The enumeration must not be translated as a whole. In MetaInfo files, translate individual items (<li/> elements) instead."},
	"description-heading-markup-invalid":            {'E', "Section headings (`description/heading`) are plain text and must not contain any markup, not even <em/> or <code/>. The markup will be removed when the metadata is read."},
	"description-heading-too-long":                  {'W', "This section heading (`description/heading`) is very long and will likely not be displayed properly everywhere. A heading should be a short label for the section that follows it, and be <= 80 characters long. Use a paragraph (<p/>) for longer text."},
	"description-first-para-too-short":              {'I', "The first `description/p` paragraph of this component might be too short (< 80 characters). Please consider starting with a longer paragraph to improve how the description looks like in software centers and to provide more detailed information on this component immediately in the first paragraph."},
	"description-first-word-not-capitalized":        {'I', "The description line does not start with a capitalized word, project name or number."},
	"description-has-plaintext-url":                 {'W', "The description contains a web URL in plain text. This is not allowed, please use the <url/> tag instead to share links."},
	"description-no-valid-content":                  {'W', "The description element does not contain any valid content (paragraphs, enumerations, etc.)."},
	"description-spurious-text":                     {'W', "The description element contains raw text that is not in any paragraph or other permitted tag. This is not allowed and the additional text may be ignored by parsers or raise errors."},
	"tag-not-translatable":                          {'E', "This tag is not translatable."},
	"tag-duplicated":                                {'E', "This tag must only appear once in this context. Having multiple tags of this kind is not valid."},
	"tag-empty":                                     {'W', "The mentioned tag is empty, which is highly likely not intended as it should have content."},
	"tag-invalid-text-content":                      {'E', "The mentioned tag has text content, even though it must not contain text."},
	"cid-is-not-rdns":                               {'E', "The component ID is required to follow a reverse domain-name scheme for its name. See the AppStream specification for details."},
	"cid-desktopapp-is-not-rdns":                    {'W', "The component ID is not a reverse domain-name. Please update the ID to avoid future issues and be compatible with all AppStream implementations.\nYou may also consider to update the name of the accompanying .desktop file to follow the latest version of the Desktop-Entry specification and use a rDNS name for it as well. In any case, do not forget to mention the new desktop-entry in a <launchable/> tag for this component to keep the application launchable from software centers and the .desktop file data associated with the metainfo data."},
	"cid-maybe-not-rdns":                            {'I', "The component ID might not follow the reverse domain-name schema (the TLD used by it is not known to the validator)."},
	"cid-invalid-character":                         {'E', "The component ID contains an invalid character. Only ASCII characters, dots and numbers are permitted."},
	"cid-punctuation-prefix":                        {'E', "The component ID starts with punctuation. This is not allowed."},
	"cid-rdns-contains-hyphen":                      {'W', "The component ID contains a hyphen/minus in its domain part. Using a hyphen is strongly discouraged to improve interoperability with other tools such as D-Bus. A good option is to replace any hyphens with underscores (`_`). Hyphens are only allowed in the last segment of a component ID."},
	"cid-has-number-prefix":                         {'I', "The component ID contains a segment starting with a number. Starting a segment of the reverse-DNS ID with a number is strongly discouraged, to keep interoperability with other tools such as D-Bus. Ideally, prefix these segments with an underscore."},
	"cid-contains-uppercase-letter":                 {'P', "The component ID should only contain lowercase characters."},
	"cid-domain-not-lowercase":                      {'E', "The domain part of the rDNS component ID (first two parts) must only contain lowercase characters."},
	"cid-missing-affiliation-freedesktop":           {'W', "The component is part of the Freedesktop project, but its ID does not start with fd.o's reverse-DNS name (\"org.freedesktop\")."},
	"cid-missing-affiliation-kde":                   {'W', "The component is part of the KDE project, but its ID does not start with KDE's reverse-DNS name (\"org.kde\")."},
	"cid-missing-affiliation-gnome":                 {'I', "The component is part of the GNOME project, but its ID does not start with GNOME's reverse-DNS name (\"org.gnome\")."},
	"spdx-expression-invalid":                       {'E', "The SPDX license expression is invalid and could not be parsed."},
	"spdx-license-unknown":                          {'W', "The license ID was not found in the SPDX database. Please check that the license ID is written in an SPDX-conformant way and is a valid free software license."},
	"metadata-license-too-complex":                  {'E', "The metadata itself seems to be licensed under a complex collection of licenses. Please license the data under a simple permissive license, like FSFAP, MIT or CC0-1.0 to allow distributors to include it in mixed data collections without the risk of license violations due to mutually incompatible licenses."},
	"metadata-license-invalid":                      {'E', "The metadata itself does not seem to be licensed under a permissive license. Please license the data under a permissive license, like FSFAP, CC0-1.0 or 0BSD to allow distributors to include it in mixed data collections without the risk of license violations due to mutually incompatible licenses."},
	"update-contact-no-mail":                        {'W', "The update-contact does not appear to be a valid email address (escaping of `@` is only allowed as `_at_` or `_AT_`)."},
	"screenshot-invalid-env-style":                  {'W', "The `environment` property is set to an unrecognized graphical environment/style combination."},
	"screenshot-invalid-width":                      {'W', "The `width` property must be a positive integer."},
	"screenshot-invalid-height":                     {'W', "The `height` property must be a positive integer."},
	"screenshot-invalid-scale":                      {'W', "The `scale` property must be a positive integer."},
	"screenshot-image-invalid-type":                 {'E', "The image type must be either `source` or `thumbnail`."},
	"screenshot-image-missing-width":                {'W', "The `width` property must be present if the image type is `thumbnail`."},
	"screenshot-image-missing-height":               {'W', "The `height` property must be present if the image type is `thumbnail`."},
	"screenshot-image-source-duplicated":            {'E', "There can only be one `source` image per screenshot and language."},
	"screenshot-image-no-source":                    {'E', "A screenshot must have at least one untranslated image of type `source`."},
	"screenshot-image-no-source-but-en-locale":      {'E', "A screenshot must have at least one untranslated image of type `source`, which could not be found. Instead, a tag with an `en` locale (`xml:lang=en`) was found, which is likely intended to be the translatable image. Please remove the XML localization attribute in this case."},
	"screenshot-image-not-found":                    {'W', "Unable to reach the screenshot image on its remote location - does the image exist?"},
	"screenshot-video-not-found":                    {'W', "Unable to reach the screenshot video on its remote location - does the video file exist?"},
	"screenshot-media-url-not-secure":               {'I', "Consider using a secure (HTTPS) URL to reference this screenshot image or video."},
	"screenshot-no-unscaled-image":                  {'W', "A screenshot must have at least one image that has a scaling factor of 1."},
	"screenshot-no-media":                           {'E', "A screenshot must contain at least one image or video in order to be useful. Please add an <image/> to it."},
	"screenshot-mixed-images-videos":                {'E', "A screenshot must contain either images or videos, but not both at the same time. Please use this screenshot exclusively for either static images or for videos."},
	"screenshot-no-caption":                         {'P', "The screenshot does not have a caption text. Consider adding one."},
	"screenshot-video-codec-missing":                {'I', "The screenshot video does not specify which video codec was used in a `codec` property."},
	"screenshot-video-container-missing":            {'P', "The screenshot video does not specify which container format was used in a `container` property."},
	"screenshot-video-codec-invalid":                {'W', "The selected video codec is not supported by AppStream and software centers may not be able to play the video. Only the AV1 and VP9 codecs are currently supported, using `av1` and `vp9` as values for the `codec` property."},
	"screenshot-video-container-invalid":            {'W', "The selected video container format is not supported by AppStream and software centers may not be able to play the video. Only the WebM and Matroska video containers are currently supported, using `webm` and `mkv` as values for the `container` property."},
	"screenshot-video-file-wrong-container":         {'W', "For videos, only the WebM and Matroska (.mkv) container formats are currently supported. The file extension of the referenced video does not belong to either of these formats."},
	"screenshot-default-contains-video":             {'E', "The default screenshot of a software component must not be a video. Use a static image as default screenshot and set the video as a secondary screenshot."},
	"screenshot-default-missing":                    {'W', "No screenshot is marked as default."},
	"relation-invalid-tag":                          {'W', "Found an unknown tag in a requires/recommends group. This is likely an error, because a component relation of this type is unknown."},
	"relation-item-no-value":                        {'E', "A `requires` or `recommends` item requires a value to denote a valid relation."},
	"relation-item-has-version":                     {'W', "Found `version` property on required/recommended item of a type that should not have or require a version."},
	"relation-item-missing-compare":                 {'I', "Found `version` property on this required/recommended item, but not `compare` property. It is recommended to explicitly define a comparison operation."},
	"relation-item-invalid-vercmp":                  {'E', "Invalid comparison operation on relation item. Only one of `eq/ne/lt/gt/le/ge` is permitted."},
	"relation-item-has-vercmp":                      {'I', "The relation item has a comparison operation set, but does not support any comparisons."},
	"relation-item-redefined":                       {'W', "This relation item has already been defined once for this or a different relation type. Please do not redefine relations."},
	"relation-memory-in-requires":                   {'I', "Found a memory size relation in a `requires` tag. This means users will not be able to even install the component without having enough RAM. This is usually not intended and you want to use `memory` in the `recommends` tag instead."},
	"relation-control-in-requires":                  {'I', "Found a user input control relation in a `requires` tag. This means users will not be able to even install the component without having the defined input control available on the system. This is usually not intended and you want to use `control` in the `recommends` tag instead."},
	"relation-control-value-invalid":                {'W', "This `control` item defines an unknown input method and is invalid. Check the specification for a list of permitted values."},
	"relation-display-length-value-invalid":         {'W', "This `display_length` item contains an invalid display length. Its value must be a positive integer value denoting logical pixels. Please refer to the AppStream specification for more information on this tag."},
	"relation-display-length-side-property-invalid": {'W', "This `side` property of this `display_length` item contains an invalid value. It must either be `shortest` or `longest`, or unset to imply `shortest` to make the item value refer to either the shortest or longest side of the display."},
	"relation-hardware-value-invalid":               {'W', "This `hardware` item contains an invalid value. It should be a Computer Hardware ID (CHID) UUID without braces."},
	"relation-memory-value-invalid":                 {'W', "A `memory` item must only contain a non-zero integer value, depicting a system memory size in mebibyte (MiB)"},
	"relation-internet-value-invalid":               {'W', "The set tag value is not valid for an `internet` relation."},
	"relation-internet-bandwidth-offline":           {'W', "The `bandwidth_mbitps` property is not allowed when using `offline-only` as value."},
	"relation-internet-bandwidth-value-invalid":     {'W', "The value of this property must be a positive integer value, describing the minimum required bandwidth in mbit/s."},
	"component-type-invalid":                        {'E', "The set component type is not a recognized, valid AppStream component type."},
	"component-priority-in-metainfo":                {'W', "The component has a priority value set. This is not allowed in metainfo files."},
	"component-merge-in-metainfo":                   {'W', "The component has a `merge` method defined. This is not allowed in metainfo files."},
	"component-id-missing":                          {'E', "The component is missing an ID (<id/> tag)."},
	"component-name-missing":                        {'E', "The component is missing a name (<name/> tag)."},
	"component-name-too-long":                       {'W', "The name of this component is excessively long and can likely not be displayed properly in most layouts."},
	"component-summary-missing":                     {'E', "The component is missing a summary (<summary/> tag)."},
	"id-tag-has-type":                               {'I', "The <id/> tag still contains a `type` property, probably from an old conversion to the recent metainfo format."},
	"multiple-pkgname":                              {'P', "The `pkgname` tag appears multiple times. You should evaluate creating a metapackage containing the metainfo and .desktop files in order to avoid defining multiple package names per component."},
	"pkgname-invalid-chars":                         {'E', "The package name contains characters that are not permitted here. A package name must start with an alphanumeric character and may only contain alphanumeric characters as well as `+`, `-`, `.`, `_` and `:`."},
	"bundle-id-invalid-chars":                       {'E', "The bundle ID contains characters that are not permitted here. It must start with an alphanumeric character and may only contain alphanumeric characters as well as `+`, `-`, `.`, `_`, `:` and `/`."},
	"name-has-dot-suffix":                           {'P', "The component name should (likely) not end with a dot (`.`)."},
	"summary-has-dot-suffix":                        {'I', "The component summary should not end with a dot (`.`)."},
	"summary-has-tabs-or-linebreaks":                {'E', "The component summary must not contain tabs or linebreaks."},
	"summary-has-url":                               {'E', "The summary must not contain any URL. Use the `<url/>` tags for links."},
	"summary-first-word-not-capitalized":            {'I', "The summary text does not start with a capitalized word, project name or number."},
	"summary-too-long":                              {'W', "The summary text is very long, and will likely not be displayed properly everywhere. It should be <= 90 characters."},
	"icon-stock-cached-has-url":                     {'E', "Icons of type `stock` or `cached` must not contain an URL, a full or an relative path to the icon. Only file basenames or stock names are allowed."},
	"icon-remote-no-url":                            {'E', "Icons of type `remote` must contain an URL to the referenced icon."},
	"icon-remote-not-found":                         {'W', "Unable to reach remote icon at the given web location - does it exist?"},
	"icon-remote-not-secure":                        {'I', "Consider using a secure (HTTPS) URL for the remote icon link."},
	"metainfo-invalid-icon-type":                    {'E', "Metainfo files may only contain icons of type `stock` or `remote`, the set type is not allowed."},
	"icon-format-unsupported":                       {'W', "This icon uses an unsupported file format. Icons should be PNG, JPEG-XL (`.jxl`) or vector graphics (`.svg`/`.svgz`) images."},
	"url-invalid-type":                              {'W', "Invalid `type` property for this `url` tag. URLs of this type are not known in the AppStream specification."},
	"url-not-reachable":                             {'W', "Unable to reach remote location that this URL references - does it exist?"},
	"url-not-secure":                                {'I', "Consider using a secure (HTTPS) URL for this web link."},
	"web-url-expected":                              {'E', "A web URL was expected for this value."},
	"url-uses-ftp":                                  {'W', "This web link uses the FTP protocol. Consider switching to HTTP(S) instead."},
	"url-redefined":                                 {'W', "An URL of this type has already been defined."},
	"url-homepage-missing":                          {'W', "This component is missing an `url` element of type `homepage` to link to the project's homepage."},
	"developer-name-tag-deprecated":                 {'I', "The toplevel `developer_name` element is deprecated. Please use the `name` element in a `developer` block instead."},
	"developer-info-missing":                        {'I', "This component contains no `developer` element with information about its author."},
	"developer-id-missing":                          {'I', "The `developer` element is missing an `id` property, containing a unique string ID for the developer. Consider adding a unique ID."},
	"developer-id-invalid":                          {'W', "The developer-ID is invalid. It should be an rDNS string identifying the developer, or a Fediverse handle. It must also only contain lowercase ASCII letters, numbers and punctuation."},
	"developer-name-missing":                        {'W', "The `developer` block does not have a `name` element with a human-readable project author name."},
	"developer-name-has-url":                        {'W', "The `name` child of a `developer` block must not contain a hyperlink."},
	"unknown-desktop-id":                            {'E', "The set value is not an identifier for a desktop environment as registered with Freedesktop.org."},
	"launchable-unknown-type":                       {'E', "This `launchable` tag has an unknown type and can not be used."},
	"launchable-duplicated":                         {'W', "This `launchable` entry was already defined for this component. Duplicate entries are not allowed and usually added by mistake."},
	"bundle-unknown-type":                           {'E', "This `bundle` tag has an unknown type and can not be used."},
	"update-contact-in-catalog-data":                {'W', "The `update_contact` tag should not be included in catalog AppStream XML."},
	"nonstandard-gnome-extension":                   {'I', "This tag is a GNOME-specific extension to AppStream and not part of the official specification. Do not expect it to work in all implementations and in all software centers."},
	"unknown-tag":                                   {'I', "Found invalid tag. Non-standard tags should be prefixed with `x-`. AppStream also provides the <custom/> tag to add arbitrary custom data to metainfo files. This tag is read by AppStream libraries and may be useful instead of defining new custom toplevel or `x-`-prefixed tags if you just want to add custom data to a metainfo file."},
	"metadata-license-missing":                      {'E', "The essential tag `metadata_license` is missing. A license for the metadata itself always has to be defined."},
	"app-description-required":                      {'E', "The component is missing a long description. Components of this type must have a long description."},
	"font-description-missing":                      {'I', "It would be useful to add a long description to this font to present it better to users."},
	"driver-firmware-description-missing":           {'I', "It is recommended to add a long description to this component to present it better to users."},
	"description-missing":                           {'P', "This generic component is missing a long description. It may be useful to add one."},
	"untranslated-description-missing":              {'E', "The component is missing an untranslated long description, but has a translated one for the English locale. You need to provide a locale-less description in English as translation template."},
	"desktop-app-launchable-missing":                {'E', "This `desktop-application` component is missing a `desktop-id` launchable tag. This means that this application can not be launched and has no association with its desktop-entry file. It also means no icon data or category information from the desktop-entry file will be available, which will result in this application being ignored entirely."},
	"desktop-app-launchable-omitted":                {'I', "This `desktop-application` component has no `desktop-id` launchable tag, however it contains all the necessary information to display the application. The omission of the launchable entry means that this application can not be launched directly from installers or software centers. If this is intended, this information can be ignored, otherwise it is strongly recommended to add a launchable tag as well."},
	"console-app-no-binary":                         {'W', "Type `console-application` component, but no information about binaries in $PATH was provided via a `provides/binary` tag."},
	"web-app-no-url-launchable":                     {'E', "This `web-application` component is missing a `launchable` tag of type `url`."},
	"web-app-no-icon":                               {'E', "This `web-application` component is missing a `icon` tag to specify a valid icon."},
	"web-app-no-category":                           {'W', "This `web-application` component is missing categorizations. A `categories` block is likely missing."},
	"font-no-font-data":                             {'E', "Type `font` component, but no font information was provided via a `provides/font` tag."},
	"driver-no-modalias":                            {'W', "Type `driver` component, but no modalias information was provided via a `provides/modalias` tag."},
	"extends-not-allowed":                           {'E', "An `extends` tag is specified, but the component is not of type `addon`, `localization` or `repository`."},
	"addon-extends-missing":                         {'E', "The component is an addon, but no `extends` tag was specified."},
	"localization-extends-missing":                  {'I', "This `localization` component is missing an `extends` tag, to specify the components it adds localization to."},
	"localization-no-languages":                     {'E', "This `localization` component does not define any languages this localization is for."},
	"service-no-service-launchable":                 {'E', "This `service` component is missing a `launchable` tag of type `service`."},
	"metainfo-suggestion-type-invalid":              {'W', "Suggestions of any type other than `upstream` are not allowed in metainfo files."},
	"category-invalid":                              {'W', "The category name is not valid. Refer to the XDG Menu Specification for a list of valid category names."},
	"all-categories-ignored":                        {'W', "All categories for this component have been ignored, either because they were invalid or because they are of low quality (e.g. custom 'X-' prefixed or toolkit ones like 'GTK' or 'Qt'). Please fix your category names, or add more categories."},
	"app-categories-missing":                        {'E', "This component is in no valid categories, even though it should be. Please check its metainfo file and desktop-entry file."},
	"screenshot-caption-too-long":                   {'I', "The screenshot caption is too long (should be <= 100 characters)"},
	"file-read-failed":                              {'E', "Unable to read file."},
	"xml-markup-invalid":                            {'E', "The XML of this file is malformed."},
	"component-catalog-tag-invalid":                 {'E', "Invalid tag found in catalog metadata. Only `component` tags are permitted."},
	"metainfo-ancient":                              {'E', "The metainfo file uses an ancient version of the AppStream specification, which can not be validated. Please migrate it to version 0.6 (or higher). Modern files use the `component` root tag and include many other differences, so check for changes carefully when modernizing the data."},
	"root-tag-unknown":                              {'E', "This XML document has an unknown root tag. Maybe this file is not a metainfo document?"},
	"metainfo-filename-cid-mismatch":                {'W', "The metainfo filename does not match the component ID."},
	"desktop-file-load-failed":                      {'E', "Unable to load the desktop-entry file associated with this component."},
	"desktop-file-not-found":                        {'W', "This component metadata refers to a non-existing .desktop file."},
	"desktop-entry-category-invalid":                {'W', "A category defined in the desktop-entry file is not valid. Refer to the XDG Menu Specification for a list of valid categories."},
	"desktop-entry-bad-data":                        {'W', "Error while reading some data from the desktop-entry file."},
	"desktop-entry-value-invalid-chars":             {'W', "The value of this desktop-entry field contains invalid or non-printable UTF-8 characters, which can not be displayed properly."},
	"desktop-entry-locale-invalid":                  {'W', "The locale of this localized desktop-entry key is not a valid POSIX locale name, so the key was ignored. Locales should look like `de`, `pt_BR` or `sr@latin`, as described in the Desktop Entry Specification."},
	"desktop-entry-value-quoted":                    {'W', "This desktop-entry field value is quoted, which is likely unintentional."},
	"desktop-entry-hidden-set":                      {'W', "This desktop-entry file has the 'Hidden' property set. This is wrong for vendor-installed .desktop files, and nullifies all effects this .desktop file has (including MIME associations), which most certainly is not intentional."},
	"desktop-entry-empty-onlyshowin":                {'W', "This desktop-entry file has the 'OnlyShowIn' property set with an empty value. This might not be intended, as this will hide the application from all desktops. If you do want to hide the application from all desktops, using 'NoDisplay=true' is more explicit."},
	"dir-no-metadata-found":                         {'I', "No AppStream metadata was found in this directory or directory tree."},
	"dir-applications-not-found":                    {'P', "No XDG applications directory found."},
	"metainfo-legacy-path":                          {'W', "The metainfo file is stored in a legacy path. Please place it in `/usr/share/metainfo/`."},
	"metainfo-multiple-components":                  {'W', "The metainfo file specifies multiple components. This is not allowed."},
	"releases-not-in-order":                         {'W', "The releases are not sorted in a latest to oldest version order. This is required as some tools will assume that the latest version is always at the top. Sorting releases also increases overall readability of the metainfo file."},
	"releases-type-invalid":                         {'E', "The type of the releases block is invalid. It needs to either `embedded` (the default) or `external`."},
	"releases-url-insecure":                         {'E', "The URL to an external release metadata file is insecure. This is not allowed, please use HTTPS URLs only."},
	"releases-download-failed":                      {'E', "Failed to download release metadata."},
	"releases-external-not-found":                   {'W', "A local release metadata file was not found. It is strongly recommended to validate this metadata together with the main MetaInfo file."},
	"release-urgency-invalid":                       {'W', "The value set as release urgency is not a known urgency value."},
	"release-type-invalid":                          {'W', "The value set as release type is invalid."},
	"release-version-missing":                       {'E', "The release is missing the `version` property."},
	"release-time-missing":                          {'E', "The release entry is missing either the `date` (preferred) or the `timestamp` property."},
	"release-time-missing-for-snapshot":             {'I', "The release entry is missing the `date` property. Ensure to add it before publishing the snapshot release."},
	"release-timestamp-invalid":                     {'E', "The release timestamp is invalid."},
	"release-description-outside-tag":               {'E', "The release description must be put inside a `description` tag"},
	"artifact-type-invalid":                         {'E', "The value set as artifact type is invalid. Must be either `source` or `binary`."},
	"artifact-bundle-type-invalid":                  {'W', "The value set as artifact bundle type is invalid."},
	"artifact-invalid-platform-triplet":             {'W', "The platform triplet for this release is invalid. It must be in the form of `architecture-oskernel-osenv` - refer to the AppStream documentation or information on normalized GNU triplets for more information and valid fields."},
	"artifact-checksum-type-invalid":                {'E', "The selected checksumming algorithm is unsupported or unknown."},
	"artifact-size-type-invalid":                    {'E', "The size type is unknown. Must be `download` or `installed`."},
	"artifact-filename-not-basename":                {'E', "The artifact filename must be a file basename, not a (relative or absolute) path."},
	"release-issue-type-invalid":                    {'E', "The value set as release issue type is invalid."},
	"release-issue-is-cve-but-no-cve-id":            {'W', "The issue is tagged at security vulnerability with a CVE number, but its value does not look like a valid CVE identifier."},
	"release-issue-is-gcve-but-no-gcve-id":          {'W', "The issue is tagged as security vulnerability with a GCVE identifier, but its value is not a valid `GCVE-<GNA-ID>-<GNA-VALUE>` identifier. The GNA-ID must be a number without leading zeros. The GNA-VALUE may only contain letters, digits and any of `-._+`, and must start and end with a letter or digit. The whole identifier must not be longer than 100 characters. Identifiers for existing CVEs must have the form `GCVE-0-<YEAR>-<UNIQUE-ID>`."},
	"releases-info-missing":                         {'P', "This component is missing information about releases. Consider adding a `releases` tag to describe releases and their changes."},
	"invalid-iso8601-date":                          {'W', "The AppStream specification requires a complete, ISO 8601 date string with at least day-granularity to denote dates. Please ensure the date string is valid."},
	"circular-component-relation":                   {'W', "This component extends, provides, requires or recommends itself, which is certainly not intended and may confuse users or machines dealing with this metadata."},
	"runtime-project-license-no-ref":                {'I', "Licenses for `runtime` components are usually too complex to reflect them in a simple SPDX expression. Consider using a `LicenseRef` and a web URL as value for this component's `project_license`. E.g. `LicenseRef-free=https://example.com/licenses.html`"},
	"runtime-no-provides":                           {'P', "Since a `runtime` component consists of multiple other software components, their component-IDs may be listed in a `<provides/>` section for this runtime."},
	"unknown-provides-item-type":                    {'I', "The type of the item that the component provides is not known to AppStream."},
	"mimetypes-tag-deprecated":                      {'W', "The toplevel `mimetypes` tag is deprecated. Please use `mediatype` tags in a `provides` block instead to indicate that your software provides a media handler for the given types."},
	"content-rating-missing":                        {'I', "This component has no `content_rating` tag to provide age rating information. You can generate the tag data online by answering a few questions at https://hughsie.github.io/oars/"},
	"content-rating-type-missing":                   {'E', "The `type` attribute of this `content_rating` element is missing or empty."},
	"content-rating-type-invalid":                   {'E', "The `type` attribute of the `content_rating` element has an invalid value."},
	"content-rating-invalid-tag":                    {'E', "The `content_rating` tag can only contain `content_attribute` children."},
	"content-attribute-id-missing":                  {'E', "The `id` attribute of the `content_attribute` element is missing or empty."},
	"content-attribute-id-invalid":                  {'E', "The `id` attribute of the `content_attribute` element has an invalid value."},
	"content-attribute-value-empty":                 {'E', "The `content_attribute` tag needs a value."},
	"content-attribute-value-unknown":               {'E', "The `content_attribute` tag value is unknown."},
	"content-attribute-value-invalid":               {'E', "The `content_attribute` tag value is invalid for the given id."},
	"content-attribute-id-duplicated":               {'E', "A `content_attribute` tag with this ID has already been defined."},
	"usertag-missing-namespace":                     {'E', "This `tag` is missing a `namespace` attribute."},
	"usertag-invalid":                               {'E', "This tag or its namespace contains invalid characters. Only lower-cased ASCII letters, numbers, dots, hyphens and underscores are permitted."},
	"branding-color-type-invalid":                   {'E', "The type of this color is not valid."},
	"branding-color-scheme-type-invalid":            {'E', "The value of this color scheme preference is not valid."},
	"branding-color-scheme-wrong-property":          {'E', "The name of the color scheme property is wrong. It should be `scheme_preference`."},
	"branding-color-invalid":                        {'E', "This color is not a valid HTML color code."},
	"branding-color-duplicated":                     {'E', "A color for this type/scheme combination was already set. Colors must be unique per type/scheme."},
	"reference-doi-invalid":                         {'W', "The given DOI (Digital Object Identifier) for this reference item is not valid."},
	"reference-citation-url-invalid":                {'W', "The value for this citation reference item must be an URL to a CFF (Citation File Format) file."},
	"reference-registry-name-missing":               {'E', "This registry reference item is missing the `name` property to denote the name of the registry it is about."},
	"reference-registry-name-unknown":               {'W', "The registry for this reference item is unknown. This may be due to a typing error, or the registry needs to be registered with AppStream."},
	"reference-value-missing":                       {'E', "The reference item is missing a value."},
	"custom-invalid-tag":                            {'E', "The `custom` tag can only contain `value` children."},
	"custom-key-missing":                            {'E', "This `custom` tag value is missing a `key` attribute."},
	"custom-key-duplicated":                         {'E', "A key can only be used once."},
	"custom-value-empty":                            {'I', "This custom value is empty."},
	"metainfo-localized-keywords-tag":               {'E', "A `keywords` tag must not be localized in metainfo files (upstream metadata). Localize the individual keyword entries instead."},
}

func wordSet(s string) map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields(s) {
		m[w] = true
	}
	return m
}

var dataTLD = wordSet(`
aaa aarp abb abc able ac aco ad ads ae aeg aero af afl ag ai aig akdn al ally am amex anz ao aol
app aq ar arab army arpa art arte as asda asia at au audi auto aw aws ax axa az ba baby band bank
bar bb bbc bbt bbva bcg bcn bd be beer best bet bf bg bh bi bid bike bing bio biz bj blog blue bm
bms bmw bn bo bofa bom bond boo book bot box br bs bt buy buzz bv bw by bz bzh ca cab cafe cal
call cam camp car care cars casa case cash cat cba cbn cbre cc cd ceo cern cf cfa cfd cg ch chat
ci citi city ck cl club cm cn co com cool coop cpa cr crs cu cv cw cx cy cyou cz dad data date day
dclk dds de deal dell desi dev dhl diet dish diy dj dk dm dnp do docs dog dot dtv dvag dvr dz eat
ec eco edu ee eg er erni es esq et eu eus fage fail fan fans farm fast fi fido film fire fish fit
fj fk flir fly fm fo foo food ford fox fr free frl ftr fun fund fyi ga gal game gap gay gb gbiz gd
gdn ge gea gent gf gg ggee gh gi gift gl gle gm gmbh gmo gmx gn gold golf goog gop got gov gp gq
gr gs gt gu guge guru gw gy hair haus hbo hdfc help here hiv hk hkt hm hn host hot how hr hsbc ht
hu ibm icbc ice icu id ie ieee ifm il im imdb immo in inc info ing ink int io iq ir is ist it itau
itv java jcb je jeep jio jll jm jmp jnj jo jobs jot joy jp jprs kddi ke kfh kg kh ki kia kids kim
kiwi km kn kp kpmg kpn kr krd kred kw ky kz la land lat law lb lc lds lego lgbt li lidl life like
limo link live lk llc llp loan lol love lpl lr ls lt ltd ltda lu luxe lv ly ma maif man map mba mc
md me med meet meme men menu mg mh mil mini mint mit mk ml mlb mls mm mma mn mo mobi moda moe moi
mom moto mov mp mq mr ms msd mt mtn mtr mu mv mw mx my mz na nab name navy nba nc ne nec net new
news next nf nfl ng ngo nhk ni nico nike nl no now np nr nra nrw ntt nu nyc nz obi ollo om one ong
onl ooo open org ott ovh pa page pars pay pccw pe pet pf pg ph phd pics pid pin ping pink pk pl
play plus pm pn pnc pohl porn post pr pro prod prof pru ps pt pub pw pwc py qa qpon re read red
reit ren rent rest rich ril rio rip ro room rs rsvp ru ruhr run rw rwe sa safe sale sap sarl sas
save saxo sb sbi sbs sc scb scot sd se seat seek sew sex sexy sfr sg sh shia shop show si silk
sina site sj sk ski skin sky sl sm sn sncf so sohu song sony soy spa spot sr srl ss st star stc su
surf sv sx sy sz tab talk tax taxi tc tci td tdk team tech tel teva tf tg th thd tiaa tips tj tjx
tk tl tm tn to top town toys tr trv tt tube tui tv tvs tw tz ua ubs ug uk uno uol ups us uy uz va
vana vc ve vet vg vi vig vin vip visa viva vivo vn vote voto vu wang web wed weir wf wien wiki win
wine wme work wow ws wtc wtf xbox xin xxx xyz ye yoga you yt yun za zara zero zip zm zone zw
`)

var dataCategories = wordSet(`
2DGraphics 3DGraphics Accessibility ActionGame Adult AdventureGame Amusement ArcadeGame Archiving
Art ArtificialIntelligence Astronomy Audio AudioVideo AudioVideoEditing Biology BlocksGame
BoardGame Building COSMIC Calculator Calendar CardGame CareProvider Chart Chat Chemistry Clock
Compression ComputerScience ConsoleOnly Construction ContactManagement Core DDE DataVisualization
Database Debugger DesktopSettings Development Dialup Dictionary DiscBurning Documentation Economy
Education Electricity Electronics Email Emulator Engineering Exercise Feed FileManager FileTools
FileTransfer Filesystem Finance FlowChart GNOME GTK GUIDesigner Game GameTool Geography Geology
Geoscience Graphics HamRadio HardwareSettings HealthFitness History Humanities IDE IRCClient
ImageProcessing InstantMessaging Java KDE KidsGame LXQt Languages LauncherStore Literature
LogicGame Maps Math MedicalSoftware Medication Midi Mindfulness Mixer Monitor Motif Music Network
News NumericalAnalysis Nutrition OCR Office P2P PDA PackageManager ParallelComputing Photography
Physics Player Presentation Printing Profiling ProjectManagement Publishing Qt RasterGraphics
Recorder RemoteAccess RevisionControl Robotics RolePlaying Scanning Science Security Sequencer
Settings Shooter Simulation Sleep Spirituality Sports SportsGame Spreadsheet StrategyGame System
TV Telephony TelephonyTools TerminalEmulator TextEditor TextTools Translation Tuner Utility
VectorGraphics Video VideoConference Viewer WebBrowser WebDevelopment WordProcessor XFCE
`)

var dataDesktops = wordSet(`
Cinnamon DDE EDE Endless GNOME KDE LXDE LXQt MATE Pantheon Plasma Razor ROX Unity XFCE
`)

var dataStyles = wordSet(`
android cinnamon dde ede gnome gnome:dark ios lxde lxqt macos mate pantheon pantheon:dark plasma
plasma-mobile plasma-mobile:dark plasma:dark razor rox unity windows xfce
`)

var dataArch = wordSet(`
arm armeb aarch64 aarch64_be aarch64_32 alpha hppa m68k mips mipsel mips64 mips64el msp430 powerpc
powerpc64 powerpc64le riscv32 riscv64 sparc sparc64 i386 x86_64 wasm32 wasm64
`)

var dataOSKernel = wordSet(`
linux darwin macos dragonfly freebsd kfreebsd netbsd openbsd windows haiku
`)

var dataOSEnv = wordSet(`
gnu gnu_ilp32 gnueabi gnueabihf gnuabin32 gnuabi64 android musl msvc cygwin
`)

var dataRegistries = wordSet(`
SciCrunch bio.tools OMICtools conda:bioconda
`)

var dataSPDX = wordSet(`
0BSD 3D-Slicer-1.0 AAL ADSL AFL-1.1 AFL-1.2 AFL-2.0 AFL-2.1 AFL-3.0 AGPL-1.0 AGPL-1.0-only
AGPL-1.0-or-later AGPL-3.0 AGPL-3.0-only AGPL-3.0-or-later ALGLIB-Documentation AMD-newlib AMDPLPA
AML AML-glslang AMPAS ANTLR-PD ANTLR-PD-fallback APAFML APL-1.0 APSL-1.0 APSL-1.1 APSL-1.2
APSL-2.0 ASWF-Digital-Assets-1.0 ASWF-Digital-Assets-1.1 Abstyles AdaCore-doc Adobe-2006
Adobe-Display-PostScript Adobe-Glyph Adobe-Utopia Advanced-Cryptics-Dictionary Afmparse Aladdin
Apache-1.0 Apache-1.1 Apache-2.0 App-s2p Arphic-1999 Artistic-1.0 Artistic-1.0-Perl
Artistic-1.0-cl8 Artistic-2.0 Artistic-dist Aspell-RU BOLA-1.1 BSD-1-Clause BSD-2-Clause
BSD-2-Clause-Darwin BSD-2-Clause-FreeBSD BSD-2-Clause-NetBSD BSD-2-Clause-Patent
BSD-2-Clause-Views BSD-2-Clause-first-lines BSD-2-Clause-pkgconf-disclaimer
BSD-2-Clause-pos-unchanged BSD-3-Clause BSD-3-Clause-Attribution BSD-3-Clause-Clear
BSD-3-Clause-HP BSD-3-Clause-LBNL BSD-3-Clause-Modification BSD-3-Clause-No-Military-License
BSD-3-Clause-No-Nuclear-License BSD-3-Clause-No-Nuclear-License-2014
BSD-3-Clause-No-Nuclear-Warranty BSD-3-Clause-Open-MPI BSD-3-Clause-OpenWebUI BSD-3-Clause-Sun
BSD-3-Clause-Tso BSD-3-Clause-acpica BSD-3-Clause-flex BSD-3-Clause-pos-unchanged BSD-4-Clause
BSD-4-Clause-Shortened BSD-4-Clause-UC BSD-4.3RENO BSD-4.3TAHOE BSD-Advertising-Acknowledgement
BSD-Attribution-HPND-disclaimer BSD-Inferno-Nettverk BSD-Mark-Modifications BSD-Protection
BSD-Source-Code BSD-Source-Code-no-disclaimer BSD-Source-alt-GPL BSD-Source-beginning-file
BSD-Systemics BSD-Systemics-W3Works BSD-ask-to-endorse BSL-1.0 BUSL-1.1 BaKoMa Baekmuk Bahyph Barr
Beerware BitTorrent-1.0 BitTorrent-1.1 Bitstream-Charter Bitstream-Vera BlueOak-1.0.0 Boehm-GC
Boehm-GC-without-fee Borceux Brian-Gladman-2-Clause Brian-Gladman-3-Clause
Brian-Gladman-3-Clause-no-conversion Buddy Bugroff C-UDA-1.0 CAL-1.0
CAL-1.0-Combined-Work-Exception CAPEC-tou CATOSL-1.1 CC-BY-1.0 CC-BY-2.0 CC-BY-2.5 CC-BY-2.5-AU
CC-BY-3.0 CC-BY-3.0-AT CC-BY-3.0-AU CC-BY-3.0-DE CC-BY-3.0-IGO CC-BY-3.0-NL CC-BY-3.0-US CC-BY-4.0
CC-BY-NC-1.0 CC-BY-NC-2.0 CC-BY-NC-2.5 CC-BY-NC-3.0 CC-BY-NC-3.0-DE CC-BY-NC-3.0-IGO CC-BY-NC-4.0
CC-BY-NC-ND-1.0 CC-BY-NC-ND-2.0 CC-BY-NC-ND-2.5 CC-BY-NC-ND-3.0 CC-BY-NC-ND-3.0-DE
CC-BY-NC-ND-3.0-IGO CC-BY-NC-ND-4.0 CC-BY-NC-SA-1.0 CC-BY-NC-SA-2.0 CC-BY-NC-SA-2.0-DE
CC-BY-NC-SA-2.0-FR CC-BY-NC-SA-2.0-UK CC-BY-NC-SA-2.5 CC-BY-NC-SA-3.0 CC-BY-NC-SA-3.0-DE
CC-BY-NC-SA-3.0-IGO CC-BY-NC-SA-4.0 CC-BY-ND-1.0 CC-BY-ND-2.0 CC-BY-ND-2.5 CC-BY-ND-3.0
CC-BY-ND-3.0-DE CC-BY-ND-4.0 CC-BY-SA-1.0 CC-BY-SA-2.0 CC-BY-SA-2.0-UK CC-BY-SA-2.1-JP
CC-BY-SA-2.5 CC-BY-SA-3.0 CC-BY-SA-3.0-AT CC-BY-SA-3.0-DE CC-BY-SA-3.0-IGO CC-BY-SA-4.0 CC-PDDC
CC-PDM-1.0 CC-SA-1.0 CC0-1.0 CDDL-1.0 CDDL-1.1 CDL-1.0 CDLA-Permissive-1.0 CDLA-Permissive-2.0
CDLA-Sharing-1.0 CECILL-1.0 CECILL-1.1 CECILL-2.0 CECILL-2.1 CECILL-B CECILL-C CERN-OHL-1.1
CERN-OHL-1.2 CERN-OHL-P-2.0 CERN-OHL-S-2.0 CERN-OHL-W-2.0 CFITSIO CMU-Mach CMU-Mach-nodoc
CNRI-Jython CNRI-Python CNRI-Python-GPL-Compatible COIL-1.0 CPAL-1.0 CPL-1.0 CPOL-1.02 CUA-OPL-1.0
Caldera Caldera-no-preamble Catharon ClArtistic Clips Community-Spec-1.0 Condor-1.1
Cornell-Lossless-JPEG Cronyx Crossword CryptoSwift CrystalStacker Cube D-FSL-1.0 DEC-3-Clause
DL-DE-BY-2.0 DL-DE-ZERO-2.0 DOC DRL-1.0 DRL-1.1 DSDP DocBook-DTD DocBook-Schema DocBook-Stylesheet
DocBook-XML Dotseqn ECL-1.0 ECL-2.0 EFL-1.0 EFL-2.0 EPICS EPL-1.0 EPL-2.0 ESA-PL-permissive-2.4
ESA-PL-strong-copyleft-2.4 ESA-PL-weak-copyleft-2.4 EUDatagrid EUPL-1.0 EUPL-1.1 EUPL-1.2
Elastic-2.0 Entessa ErlPL-1.1 Eurosym FBM FDK-AAC FDK-MPEG-H FSFAP FSFAP-no-warranty-disclaimer
FSFUL FSFULLR FSFULLRSD FSFULLRWD FSL-1.1-ALv2 FSL-1.1-MIT FTL Fair Ferguson-Twofish Frameworx-1.0
FreeBSD-DOC FreeImage Furuseth GCR-docs GD GFDL-1.1 GFDL-1.1-invariants-only
GFDL-1.1-invariants-or-later GFDL-1.1-no-invariants-only GFDL-1.1-no-invariants-or-later
GFDL-1.1-only GFDL-1.1-or-later GFDL-1.2 GFDL-1.2-invariants-only GFDL-1.2-invariants-or-later
GFDL-1.2-no-invariants-only GFDL-1.2-no-invariants-or-later GFDL-1.2-only GFDL-1.2-or-later
GFDL-1.3 GFDL-1.3-invariants-only GFDL-1.3-invariants-or-later GFDL-1.3-no-invariants-only
GFDL-1.3-no-invariants-or-later GFDL-1.3-only GFDL-1.3-or-later GL2PS GLWTPL GPL-1.0 GPL-1.0+
GPL-1.0-only GPL-1.0-or-later GPL-2.0 GPL-2.0+ GPL-2.0-only GPL-2.0-or-later
GPL-2.0-with-GCC-exception GPL-2.0-with-autoconf-exception GPL-2.0-with-bison-exception
GPL-2.0-with-classpath-exception GPL-2.0-with-font-exception GPL-3.0 GPL-3.0+ GPL-3.0-only
GPL-3.0-or-later GPL-3.0-with-GCC-exception GPL-3.0-with-autoconf-exception Game-Programming-Gems
Giftware Glide Glulxe Graphics-Gems Gutmann HDF5 HIDAPI HP-1986 HP-1989 HPND HPND-DEC
HPND-Fenneberg-Livingston HPND-INRIA-IMAG HPND-Intel HPND-Kevlin-Henney HPND-MIT-disclaimer
HPND-Markus-Kuhn HPND-Netrek HPND-Pbmplus HPND-SMC HPND-UC HPND-UC-export-US HPND-X11 HPND-doc
HPND-doc-sell HPND-export-US HPND-export-US-acknowledgement HPND-export-US-modify HPND-export2-US
HPND-merchantability-variant HPND-sell-MIT-disclaimer-xserver HPND-sell-regexpr HPND-sell-variant
HPND-sell-variant-MIT-disclaimer HPND-sell-variant-MIT-disclaimer-rev
HPND-sell-variant-critical-systems HTMLTIDY HaskellReport Hippocratic-2.1 Hippocratic-3.0-core
IBM-pibs ICU IEC-Code-Components-EULA IJG IJG-short IPA IPL-1.0 ISC ISC-Veillard ISO-permission
ImageMagick Imlib2 Info-ZIP Informatica Inner-Net-2.0 InnoSetup Intel Intel-ACPI Interbase-1.0
JPL-image JPNIC JSON Jam JasPer-2.0 Kastrup Kazlib Knuth-CTAN LAL-1.2 LAL-1.3 LGPL-2.0 LGPL-2.0+
LGPL-2.0-only LGPL-2.0-or-later LGPL-2.1 LGPL-2.1+ LGPL-2.1-only LGPL-2.1-or-later LGPL-3.0
LGPL-3.0+ LGPL-3.0-only LGPL-3.0-or-later LGPLLR LOOP LPD-document LPL-1.0 LPL-1.02 LPPL-1.0
LPPL-1.1 LPPL-1.2 LPPL-1.3a LPPL-1.3c LZMA-SDK-9.11-to-9.20 LZMA-SDK-9.22 Latex2e
Latex2e-translated-notice Leptonica LiLiQ-P-1.1 LiLiQ-R-1.1 LiLiQ-Rplus-1.1 Libpng Linux-OpenIB
Linux-man-pages-1-para Linux-man-pages-copyleft Linux-man-pages-copyleft-2-para
Linux-man-pages-copyleft-var Lucida-Bitmap-Fonts MIPS MIT MIT-0 MIT-CMU MIT-Click MIT-Festival
MIT-Khronos-old MIT-Modern-Variant MIT-STK MIT-Wu MIT-advertising MIT-enna MIT-feh
MIT-kdevelop-ideal MIT-open-group MIT-testregex MITNFA MMIXware MMPL-1.0.1 MPEG-SSG MPL-1.0
MPL-1.1 MPL-2.0 MPL-2.0-no-copyleft-exception MS-LPL MS-PL MS-RL MTLL MVT-1.1 Mackerras-3-Clause
Mackerras-3-Clause-acknowledgment MakeIndex Martin-Birgmeier McPhee-slideshow Minpack MirOS
Motosoto MulanPSL-1.0 MulanPSL-2.0 Multics Mup NAIST-2003 NASA-1.3 NBPL-1.0 NCBI-PD NCGL-UK-2.0
NCL NCSA NGPL NICTA-1.0 NIST-PD NIST-PD-TNT NIST-PD-fallback NIST-Software NLOD-1.0 NLOD-2.0 NLPL
NOSL NPL-1.0 NPL-1.1 NPOSL-3.0 NRL NTIA-PD NTP NTP-0 Naumen Net-SNMP NetCDF Newsletr Nokia Noweb
Nunit O-UDA-1.0 OAR OCCT-PL OCLC-2.0 ODC-By-1.0 ODbL-1.0 OFFIS OFL-1.0 OFL-1.0-RFN OFL-1.0-no-RFN
OFL-1.1 OFL-1.1-RFN OFL-1.1-no-RFN OGC-1.0 OGDL-Taiwan-1.0 OGL-Canada-2.0 OGL-UK-1.0 OGL-UK-2.0
OGL-UK-3.0 OGTSL OLDAP-1.1 OLDAP-1.2 OLDAP-1.3 OLDAP-1.4 OLDAP-2.0 OLDAP-2.0.1 OLDAP-2.1 OLDAP-2.2
OLDAP-2.2.1 OLDAP-2.2.2 OLDAP-2.3 OLDAP-2.4 OLDAP-2.5 OLDAP-2.6 OLDAP-2.7 OLDAP-2.8 OLFL-1.3 OML
OPL-1.0 OPL-UK-3.0 OPUBL-1.0 OSC-1.0 OSET-PL-2.1 OSL-1.0 OSL-1.1 OSL-2.0 OSL-2.1 OSL-3.0 OSSP
OpenMDW-1.0 OpenPBS-2.3 OpenSSL OpenSSL-standalone OpenVision PADL PDDL-1.0 PDL-Japan-1.0 PHP-3.0
PHP-3.01 PPL PSF-2.0 ParaType-Free-Font-1.3 Parity-6.0.0 Parity-7.0.0 Pixar Plexus
PolyForm-Noncommercial-1.0.0 PolyForm-Small-Business-1.0.0 PostgreSQL Python-2.0 Python-2.0.1
QPL-1.0 QPL-1.0-INRIA-2004 Qhull RHeCos-1.1 RPL-1.1 RPL-1.5 RPSL-1.0 RSA-MD RSCPL Rdisc Ruby
Ruby-pty SAX-PD SAX-PD-2.0 SCEA SGI-B-1.0 SGI-B-1.1 SGI-B-2.0 SGI-OpenGL SGMLUG-PM SGP4 SHL-0.5
SHL-0.51 SISSL SISSL-1.2 SL SMAIL-GPL SMLNJ SMPPL SNIA SOFA SPL-1.0 SSH-OpenSSH SSH-short
SSLeay-standalone SSPL-1.0 SUL-1.0 SWL Saxpath SchemeReport Sendmail Sendmail-8.23
Sendmail-Open-Source-1.1 SimPL-2.0 Sleepycat Soundex Spencer-86 Spencer-94 Spencer-99
StandardML-NJ SugarCRM-1.1.3 Sun-PPP Sun-PPP-2000 SunPro Symlinks TAPR-OHL-1.0 TCL TCP-wrappers
TGPPL-1.0 TMate TORQUE-1.1 TOSL TPDL TPL-1.0 TTWL TTYP0 TU-Berlin-1.0 TU-Berlin-2.0 TekHVC
TermReadKey ThirdEye TrustedQSL UCAR UCL-1.0 UMich-Merit UPL-1.0 URT-RLE Ubuntu-font-1.0 UnRAR
Unicode-3.0 Unicode-DFS-2015 Unicode-DFS-2016 Unicode-TOU UnixCrypt Unlicense Unlicense-libtelnet
Unlicense-libwhirlpool VOSTROM VSL-1.0 Vim Vixie-Cron W3C W3C-19980720 W3C-20150513 WTFNMFPL WTFPL
Watcom-1.0 Widget-Workshop WordNet Wsuipa X11 X11-distribute-modifications-variant
X11-no-permit-persons X11-swapped XFree86-1.1 XSkat Xdebug-1.03 Xerox Xfig Xnet YPL-1.0 YPL-1.1
ZPL-1.1 ZPL-2.0 ZPL-2.1 Zed Zeeff Zend-2.0 Zimbra-1.3 Zimbra-1.4 Zlib any-OSI any-OSI-perl-modules
atc-game bcrypt-Solar-Designer blessing bzip2-1.0.5 bzip2-1.0.6 check-cvs checkmk
copyleft-next-0.3.0 copyleft-next-0.3.1 curl cve-tou diffmark dtoa dvipdfm eCos-2.0 eGenix
etalab-2.0 fwlw gSOAP-1.3b generic-xts gnuplot gtkbook hdparm hyphen-bulgarian iMatix jove
libpng-1.6.35 libpng-2.0 libselinux-1.0 libtiff libutil-David-Nugent lsof magaz mailprio man2html
metamail mpi-permissive mpich2 mplus ngrep pkgconf pnmstitch psfrag psutils python-ldap radvd
snprintf softSurfer ssh-keyscan swrule threeparttable ulem w3m wwl wxWindows xinetd
xkeyboard-config-Zinoviev xlock xpp xzoom zlib-acknowledgement
`)

var dataSPDXExc = wordSet(`
389-exception Asterisk-exception Asterisk-linking-protocols-exception Autoconf-exception-2.0
Autoconf-exception-3.0 Autoconf-exception-generic Autoconf-exception-generic-3.0
Autoconf-exception-macro Bison-exception-1.24 Bison-exception-2.2 Bootloader-exception
CGAL-linking-exception CLISP-exception-2.0 Classpath-exception-2.0 Classpath-exception-2.0-short
DigiRule-FOSS-exception Digia-Qt-LGPL-exception-1.1 FLTK-exception Fawkes-Runtime-exception
Font-exception-2.0 GCC-exception-2.0 GCC-exception-2.0-note GCC-exception-3.1 GNAT-exception
GNOME-examples-exception GNU-compiler-exception GPL-3.0-389-ds-base-exception
GPL-3.0-interface-exception GPL-3.0-linking-exception GPL-3.0-linking-source-exception GPL-CC-1.0
GStreamer-exception-2005 GStreamer-exception-2008 Gmsh-exception Google-Patent-WebM
Independent-modules-exception KiCad-libraries-exception LGPL-3.0-linking-exception LLGPL
LLVM-exception LZMA-exception Libtool-exception Linux-syscall-note Nokia-Qt-exception-1.1
OCCT-exception-1.0 OCaml-LGPL-linking-exception OpenJDK-assembly-exception-1.0 PCRE2-exception
PS-or-PDF-font-exception-20170817 QPL-1.0-INRIA-2004-exception Qt-GPL-exception-1.0
Qt-LGPL-exception-1.1 Qwt-exception-1.0 RRDtool-FLOSS-exception-2.0 SANE-exception SHL-2.0 SHL-2.1
SWI-exception Simple-Library-Usage-exception Spelling-Provider-LGPL-exception Swift-exception
Texinfo-exception UBDL-exception Universal-FOSS-exception-1.0 WxWindows-exception-3.1
cryptsetup-OpenSSL-exception eCos-exception-2.0 erlang-otp-linking-exception fmt-exception
freertos-exception-2.0 gnu-javamail-exception harbour-exception i2p-gpl-java-exception
kvirc-openssl-exception libpri-OpenH323-exception mif-exception mxml-exception
openvpn-openssl-exception polyparse-exception romic-exception rsync-linking-exception
sqlitestudio-OpenSSL-exception stunnel-exception u-boot-exception-2.0 vsftpd-openssl-exception
x11vnc-openssl-exception
`)

// OARS attribute: first version that has it (0 = 1.0, 1 = 1.1) and which of
// none/mild/moderate/intense exist.
type oarsInfo struct {
	ver  int
	mask string
}

var oarsData = map[string]oarsInfo{
	"violence-cartoon":        {0, "1111"},
	"violence-fantasy":        {0, "1111"},
	"violence-realistic":      {0, "1111"},
	"violence-bloodshed":      {0, "1111"},
	"violence-sexual":         {0, "1001"},
	"drugs-alcohol":           {0, "1110"},
	"drugs-narcotics":         {0, "1110"},
	"drugs-tobacco":           {0, "1110"},
	"sex-nudity":              {0, "1111"},
	"sex-themes":              {0, "1111"},
	"language-profanity":      {0, "1111"},
	"language-humor":          {0, "1111"},
	"language-discrimination": {0, "1111"},
	"money-advertising":       {0, "1111"},
	"money-gambling":          {0, "1111"},
	"money-purchasing":        {0, "1101"},
	"social-chat":             {0, "1111"},
	"social-audio":            {0, "1011"},
	"social-contacts":         {0, "1001"},
	"social-info":             {0, "1111"},
	"social-location":         {0, "1001"},
	"sex-homosexuality":       {1, "1111"},
	"sex-prostitution":        {1, "1111"},
	"sex-adultery":            {1, "1111"},
	"sex-appearance":          {1, "1011"},
	"violence-worship":        {1, "1111"},
	"violence-desecration":    {1, "1111"},
	"violence-slavery":        {1, "1111"},
}
