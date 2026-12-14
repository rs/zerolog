import { defineConfig, godoc, markdown } from "sourcey";

export default defineConfig({
  name: "zerolog",
  siteUrl: "https://rs.github.io",
  baseUrl: "/zerolog/",
  repo: "https://github.com/rs/zerolog",
  editBranch: "master",
  navigation: {
    tabs: [
      {
        tab: "Guides",
        slug: "",
        source: markdown({
          groups: [
            { group: "Getting Started", pages: ["introduction", "quickstart"] },
            { group: "Operations", pages: ["context-and-hooks", "outputs-and-sinks"] }
          ]
        })
      },
      {
        tab: "Go API",
        slug: "go",
        source: godoc({ module: "..", packages: ["./..."], includeTests: true })
      }
    ]
  }
});
