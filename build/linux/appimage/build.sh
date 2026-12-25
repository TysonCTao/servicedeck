#!/usr/bin/env bash
# Builds a single-file AppImage from the compiled binary.
#
# linuxdeploy bundles the GTK/WebKit dependencies the binary links at run time.
# It is downloaded once per build host; the tool itself is an AppImage, so the
# build machine needs FUSE or APPIMAGE_EXTRACT_AND_RUN=1 (set below).
set -euo pipefail

APP_DIR="${APP_NAME}.AppDir"
TOOL="linuxdeploy-$(uname -m).AppImage"

rm -rf "${APP_DIR}"
mkdir -p "${APP_DIR}/usr/bin"
cp "${APP_BINARY}" "${APP_DIR}/usr/bin/${APP_NAME}"
cp "${ICON_PATH}" "${APP_DIR}/${APP_NAME}.png"
cp "${DESKTOP_FILE}" "${APP_DIR}/${APP_NAME}.desktop"

if [ ! -x "${TOOL}" ]; then
  echo "Downloading ${TOOL}"
  curl -fL --retry 3 -o "${TOOL}" \
    "https://github.com/linuxdeploy/linuxdeploy/releases/download/continuous/${TOOL}"
  chmod +x "${TOOL}"
fi

# The tool is itself an AppImage; extraction avoids requiring FUSE on build hosts.
APPIMAGE_EXTRACT_AND_RUN=1 "./${TOOL}" --appdir "${APP_DIR}" --output appimage

NEW_IMAGE=$(ls -t ./*.AppImage | grep -v 'linuxdeploy' | head -n 1 || true)
if [ -z "${NEW_IMAGE}" ]; then
  echo "linuxdeploy did not produce an AppImage" >&2
  exit 1
fi

mv "${NEW_IMAGE}" "${APP_NAME}-${ARCH}.AppImage"
echo "Created ${APP_NAME}-${ARCH}.AppImage"
