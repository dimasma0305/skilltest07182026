using System.Linq.Dynamic.Core;
using System.Reflection;
using System.Reflection.Emit;

var builder = WebApplication.CreateBuilder(args);
var app = builder.Build();
var flag = Environment.GetEnvironmentVariable("RSCTF_FLAG")?.Trim();
if (string.IsNullOrEmpty(flag))
{
    throw new InvalidOperationException("RSCTF_FLAG is required");
}
Environment.SetEnvironmentVariable("RSCTF_FLAG", null);

var secretType = AssemblyBuilder
    .DefineDynamicAssembly(new AssemblyName("RangeAudit"), AssemblyBuilderAccess.Run)
    .DefineDynamicModule("records")
    .DefineType(flag)
    .CreateTypeInfo()!;
var records = new List<ComponentRecord>
{
    new("range-ui", "8.0.4", typeof(ComponentRecord).GetTypeInfo()),
    new("query-engine", "1.4.6", secretType),
};

app.MapGet("/", () => Results.Content("""<!doctype html><title>Patch Notes</title><style>body{font:16px system-ui;max-width:760px;margin:4rem auto;background:#17191c;color:#eee}code{background:#292d32;padding:.3rem}</style><h1>Dependency inventory</h1><p>Query records with <code>GET /api/components?filter=Name.Contains(&quot;range&quot;)&amp;select=Name,Version</code>.</p><p>Scanner evidence: <code>System.Linq.Dynamic.Core 1.4.6</code>. The selector is used for audit exports.</p>""", "text/html"));
app.MapGet("/api/components", (string? filter, string? select) =>
{
    filter ??= "Name.Contains(\"range\")";
    select ??= "Name, Version";
    try
    {
        return Results.Json(
            records.AsQueryable().Where(filter).Select($"new ({select})").ToDynamicList()
        );
    }
    catch (Exception error)
    {
        return Results.BadRequest(new { error = error.Message });
    }
});
app.Run();

public record ComponentRecord(string Name, string Version, TypeInfo RuntimeType);
