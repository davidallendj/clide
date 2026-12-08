#include <iostream>

extern "C" int project_version();

int main() {
    std::cout << "Hello from version " << project_version() << '\n';
}
