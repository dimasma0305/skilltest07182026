FROM mcr.microsoft.com/dotnet/sdk:8.0.410-bookworm-slim AS build

WORKDIR /src
COPY challenge/PatchNotes.csproj challenge/Program.cs ./
RUN dotnet publish -c Release -o /out

FROM mcr.microsoft.com/dotnet/aspnet:8.0.16-bookworm-slim
WORKDIR /app
COPY --from=build /out ./
RUN useradd -r -u 10001 range

USER range
ENV ASPNETCORE_URLS=http://0.0.0.0:1337
EXPOSE 1337
ENTRYPOINT ["dotnet", "PatchNotes.dll"]
