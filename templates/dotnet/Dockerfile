# syntax=docker/dockerfile:1
# Golden-path Dockerfile for .NET. Chainguard images only; the runtime stage is
# non-root. In production, pin each image by digest; Renovate keeps them current.

FROM cgr.dev/chainguard/dotnet-sdk:latest AS build
WORKDIR /src
COPY Service.csproj ./
RUN dotnet restore
COPY . .
RUN dotnet publish -c Release -o /app --no-restore

FROM cgr.dev/chainguard/aspnet-runtime:latest
WORKDIR /app
ENV PORT=8080
COPY --from=build /app /app
USER nonroot
EXPOSE 8080
ENTRYPOINT ["dotnet", "Service.dll"]
