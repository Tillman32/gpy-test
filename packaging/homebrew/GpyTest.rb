class GpyTest < Formula
  desc "Sandbox CLI for dogfooding go-package-yourself."
  homepage "https://github.com/Tillman32/gpy-test"
  license "MIT"

  on_macos do
    if Hardware::CPU.arm?
      url "https://github.com/Tillman32/gpy-test/releases/download/{{version}}/gpy-test__darwin_arm64.tar.gz"
      sha256 "b16ce740ee55a508d07a8b871d4578dfc2c29773289473a4806359a5be9324c6"
    else
      url "https://github.com/Tillman32/gpy-test/releases/download/{{version}}/gpy-test__darwin_amd64.tar.gz"
      sha256 "54616c0f021a634a1104ef490a4ad1926b39903f97395f11cdc8e1b61f336595"
    end
  end

  on_linux do
    if Hardware::CPU.arm?
      url "https://github.com/Tillman32/gpy-test/releases/download/{{version}}/gpy-test__linux_arm64.tar.gz"
      sha256 "56382b143c6ce553f6e9f8c6bc54727b8c420af89614671789ac5bc2cdb7782b"
    else
      url "https://github.com/Tillman32/gpy-test/releases/download/{{version}}/gpy-test__linux_amd64.tar.gz"
      sha256 "b0bb3819652aab713d082639f51ede23448aadf81ac497e39947fe09fac06a86"
    end
  end

  def install
    bin.install "gpy-test"
  end

  test do
    assert_match /help/, shell_output("#{bin}/gpy-test --help")
  end
end
