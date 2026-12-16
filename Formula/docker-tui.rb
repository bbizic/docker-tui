class DockerTui < Formula
  desc "Terminal dashboard for Docker containers, logs and live metrics"
  homepage "https://github.com/bbizic/docker-tui"
  url "https://github.com/bbizic/docker-tui/releases/download/v0.1.0/docker-tui_0.1.0_source.tar.gz"
  version "0.1.0"
  sha256 "0aa6a872f264aa3b2991bb0e504177658041bfc51a37aa8359de5d054d09ee6a"

  depends_on "go" => :build

  def install
    system "go", "build", *std_go_args(ldflags: "-s -w -X main.version=v#{version}"), "./cmd/docker-tui"
  end

  test do
    assert_equal "docker-tui v#{version}", shell_output("#{bin}/docker-tui --version").strip
  end
end
