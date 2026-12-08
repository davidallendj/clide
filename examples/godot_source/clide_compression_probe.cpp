#include <zlib.h>
#include <zstd.h>

#include <array>
#include <cstring>
#include <iostream>

int main() {
    const unsigned char input[] = "Godot compression probe";
    std::array<unsigned char, 256> compressed{}, output{};
    uLongf compressed_size = compressed.size();
    uLongf output_size = output.size();
    if (compress(compressed.data(), &compressed_size, input, sizeof(input)) != Z_OK ||
        uncompress(output.data(), &output_size, compressed.data(), compressed_size) != Z_OK ||
        output_size != sizeof(input) || std::memcmp(input, output.data(), sizeof(input)) != 0) {
        return 1;
    }
    auto size = ZSTD_compress(compressed.data(), compressed.size(), input, sizeof(input), 1);
    if (ZSTD_isError(size) ||
        ZSTD_decompress(output.data(), output.size(), compressed.data(), size) != sizeof(input) ||
        std::memcmp(input, output.data(), sizeof(input)) != 0) {
        return 1;
    }
    std::cout << "Bundled zlib and Zstandard round trips passed\n";
}
