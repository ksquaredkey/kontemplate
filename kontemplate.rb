# Homebrew binary formula for Kontemplate

class Kontemplate < Formula
  desc "Kontemplate - Extremely simple Kubernetes resource templates"
  homepage "https://github.com/ksquaredkey/kontemplate"
  version "kontemplate-1.13.0-3f5def4"

  on_intel do
    url "https://github.com/ksquaredkey/kontemplate/releases/download/v1.13.0/kontemplate-1.13.0-3f5def4-darwin-amd64.tar.gz"
    sha256 "ebb04292c43c0ff8a9d79647ba82c7b5f1d4595692e449239208cc1ec13ec750"
  end

  on_arm do
    url "https://github.com/ksquaredkey/kontemplate/releases/download/v1.13.0/kontemplate-1.13.0-3f5def4-darwin-arm64.tar.gz"
    sha256 "700ec5a1ff8a9699175035fa1801df602520e86cb573a73c61df22da3814d8a5"
  end

  def install
    bin.install "kontemplate"
  end
end
