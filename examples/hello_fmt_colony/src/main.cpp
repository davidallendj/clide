#include <string>

#include <fmt/format.h>
#include <plf_colony.h>

int main() {
    plf::colony<std::string> messages;
    messages.insert("Hello, world!");

    for (const auto& message : messages) {
        fmt::print("{}\n", message);
    }
}
