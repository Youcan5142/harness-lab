using System.Diagnostics;
using System.Text;

namespace Factory;

/// <summary>外部コマンドを動かして、出力と終了コードを受け取る。</summary>
internal sealed record ProcResult(int ExitCode, string Output, TimeSpan Duration, bool TimedOut)
{
    public bool Ok => ExitCode == 0 && !TimedOut;
}

internal static class Proc
{
    public static ProcResult Run(
        string fileName,
        IEnumerable<string> args,
        string cwd,
        TimeSpan? timeout = null,
        IDictionary<string, string?>? env = null,
        bool clearEnv = false)
    {
        var psi = new ProcessStartInfo(fileName)
        {
            WorkingDirectory = cwd,
            RedirectStandardOutput = true,
            RedirectStandardError = true,
            UseShellExecute = false,
        };
        foreach (var a in args)
        {
            psi.ArgumentList.Add(a);
        }

        if (clearEnv)
        {
            psi.Environment.Clear();
        }

        if (env is not null)
        {
            foreach (var (k, v) in env)
            {
                psi.Environment[k] = v;
            }
        }

        psi.Environment["DOTNET_CLI_TELEMETRY_OPTOUT"] = "1";
        psi.Environment["DOTNET_NOLOGO"] = "1";

        var sb = new StringBuilder();
        var sw = Stopwatch.StartNew();
        using var p = new Process { StartInfo = psi };
        p.OutputDataReceived += (_, e) => { if (e.Data is not null) { lock (sb) { sb.AppendLine(e.Data); } } };
        p.ErrorDataReceived += (_, e) => { if (e.Data is not null) { lock (sb) { sb.AppendLine(e.Data); } } };
        p.Start();
        p.BeginOutputReadLine();
        p.BeginErrorReadLine();
        var limit = timeout ?? TimeSpan.FromMinutes(30);
        var finished = p.WaitForExit((int)limit.TotalMilliseconds);
        if (!finished)
        {
            try { p.Kill(entireProcessTree: true); } catch (InvalidOperationException) { }
            p.WaitForExit();
        }
        else
        {
            p.WaitForExit();
        }

        sw.Stop();
        lock (sb)
        {
            return new ProcResult(finished ? p.ExitCode : -1, sb.ToString(), sw.Elapsed, !finished);
        }
    }

    /// <summary>設定ファイルに書いた1行のコマンドを、OSのシェルで動かす。</summary>
    public static ProcResult Shell(string commandLine, string cwd, TimeSpan timeout, IDictionary<string, string?> env, bool clearEnv)
    {
        return OperatingSystem.IsWindows()
            ? Run("cmd.exe", ["/d", "/s", "/c", commandLine], cwd, timeout, env, clearEnv)
            : Run("/bin/bash", ["-c", commandLine], cwd, timeout, env, clearEnv);
    }

    public static ProcResult Git(string cwd, params string[] args) => Run("git", args, cwd, TimeSpan.FromMinutes(2));

    public static string GitOut(string cwd, params string[] args)
    {
        var r = Git(cwd, args);
        if (!r.Ok)
        {
            throw new InvalidOperationException($"git {string.Join(' ', args)} が失敗しました:\n{r.Output}");
        }

        return r.Output.Trim();
    }
}
