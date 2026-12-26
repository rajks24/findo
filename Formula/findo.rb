class Findo < Formula
  desc "Save, search, and reuse terminal commands, snippets, and notes"
  homepage "https://github.com/rajks24/findo"
  license "MIT"
  head "https://github.com/rajks24/findo.git", branch: "main"

  depends_on "go" => :build
  depends_on "fzf"

  def install
    system "go", "build", *std_go_args
    generate_completions_from_executable(bin/"findo", shell_parameter_format: :cobra)
  end

  def caveats
    <<~EOS
      For history capture, editable prompt insertion, and live aliases in zsh,
      add this line after your alias definitions in your zsh startup file:
        eval "$(command findo init zsh)"
    EOS
  end

  test do
    ENV["FINDO_FILE"] = (testpath/"commands.toml").to_s
    ENV["FINDO_CONFIG"] = (testpath/"config.toml").to_s
    system bin/"findo", "add", "echo brew-test", "--name", "brew-test"
    assert_match "echo brew-test", shell_output("#{bin}/findo run --print brew-test")
  end
end
