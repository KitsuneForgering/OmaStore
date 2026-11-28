#!/bin/sh
# Build and test dependencies of the aarch64 build (CI and release), in a
# Debian trixie container: Arch Linux publishes no aarch64 image. Its Qt 6.8 is
# older than Omarchy's, so the interface built with it runs there.
#
# Packages come from the Debian snapshot the container image was built from,
# which the image records as a comment in its sources: pinning the image digest
# in the workflows pins them too. It rewrites the apt sources, so run it only in
# a disposable container.
set -eu
sources=/etc/apt/sources.list.d/debian.sources
sed -i -e '/^URIs:/d' -e 's|^# http://snapshot|URIs: http://snapshot|' "$sources"
grep -q '^URIs: http://snapshot' "$sources" || {
  echo "no Debian snapshot recorded in $sources" >&2
  exit 1
}
apt-get -o Acquire::Check-Valid-Until=false -o Acquire::Retries=3 update
apt-get -o Acquire::Retries=3 install -y --no-install-recommends cmake ninja-build g++ make binutils git \
  qt6-base-dev qt6-declarative-dev qt6-declarative-dev-tools qt6-svg-dev \
  qt6-tools-dev qt6-l10n-tools libgl-dev libvulkan-dev libxkbcommon-dev \
  qt6-svg-plugins qml6-module-qtquick qml6-module-qtquick-controls \
  qml6-module-qtquick-layouts qml6-module-qtquick-templates qml6-module-qtquick-window \
  qml6-module-qtquick-dialogs qml6-module-qtqml-workerscript
