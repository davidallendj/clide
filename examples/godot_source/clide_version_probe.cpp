#include "core/version.h"

#include <iostream>

int main() {
    std::cout << GODOT_VERSION_FULL_NAME << '\n' << GODOT_VERSION_HASH << '\n';
}
