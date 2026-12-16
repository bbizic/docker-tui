#!/bin/sh
set -eu
version=${1:?pass a version without the v prefix}
case "$version" in
  *[!0-9A-Za-z.-]*) exit 1 ;;
esac
archive="docker-tui_${version}_source.tar.gz"
hash=$(shasum -a 256 "dist/$archive")
cat <<RUBY
class DockerTui < Formula
  desc "Terminal dashboard for Docker containers, logs and live metrics"
  homepage "https://github.com/bbizic/docker-tui"
  url "https://github.com/bbizic/docker-tui/releases/download/v$version/$archive"
  version "$version"
  sha256 "${hash%% *}"

  depends_on "go" => :build

  def install
    system "go", "build", *std_go_args(ldflags: "-s -w -X main.version=v#{version}"), "./cmd/docker-tui"
  end

  test do
    assert_equal "docker-tui v#{version}", shell_output("#{bin}/docker-tui --version").strip
  end
end
RUBY
