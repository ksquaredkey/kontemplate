# Homebrew binary formula for Kontemplate

class Kontemplate < Formula
  desc "Kontemplate - Extremely simple Kubernetes resource templates"
  homepage "https://github.com/ksquaredkey/kontemplate"
  version "kontemplate-1.12.0-2aa92ce"

  on_intel do
    url "https://github.com/ksquaredkey/kontemplate/releases/download/v1.12.0/kontemplate-1.12.0-2aa92ce-darwin-amd64.tar.gz"
    sha256 "7bd81dd9e16896a4c2ae69bcecdd5dfa1540e997f505d0ebccb8820872340570"
  end

  on_arm do
    url "https://github.com/ksquaredkey/kontemplate/releases/download/v1.12.0/kontemplate-1.12.0-2aa92ce-darwin-arm64.tar.gz"
    sha256 "515dc354068da2e6e55f390cf244421be33e06bce8ed715482dc540f304a44ce"
  end

  def install
    bin.install "kontemplate"
  end
end
