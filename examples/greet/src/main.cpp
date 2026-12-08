#include <CLI/CLI.hpp>
#include <fmt/format.h>
#include <nlohmann/json.hpp>

#include <string>

int main(int argc, char** argv) {
    CLI::App app{"Print a JSON greeting"};
    std::string name = "world";
    app.add_option("-n,--name", name, "Who to greet");
    CLI11_PARSE(app, argc, argv);

    nlohmann::json greeting{{"message", fmt::format("Hello, {}!", name)}};
    fmt::print("{}\n", greeting.dump());
}
