#include <boost/algorithm/string/trim.hpp>
#include <curl/curl.h>

#include <iostream>
#include <string>

static size_t receive(char* data, size_t size, size_t count, void* user) {
    auto& body = *static_cast<std::string*>(user);
    if (size != 0 && count > (4096 - body.size()) / size) {
        return 0;
    }
    const auto bytes = size * count;
    try {
        body.append(data, bytes);
        return bytes;
    } catch (...) {
        return 0;
    }
}

int main(int argc, char** argv) {
    if (argc > 2) {
        std::cerr << "Usage: hello_boost_curl [URL]\n";
        return 1;
    }
    const auto initialized = curl_global_init(CURL_GLOBAL_DEFAULT);
    if (initialized != CURLE_OK) {
        std::cerr << curl_easy_strerror(initialized) << '\n';
        return 1;
    }
    CURL* curl = curl_easy_init();
    if (!curl) {
        std::cerr << "Could not create a libcurl handle\n";
        curl_global_cleanup();
        return 1;
    }
    std::string body;
    curl_easy_setopt(curl, CURLOPT_URL, argc == 2 ? argv[1] : "http://127.0.0.1:8091/hello.txt");
    curl_easy_setopt(curl, CURLOPT_PROTOCOLS_STR, "http,https");
    curl_easy_setopt(curl, CURLOPT_TIMEOUT, 10L);
    curl_easy_setopt(curl, CURLOPT_FAILONERROR, 1L);
    curl_easy_setopt(curl, CURLOPT_WRITEFUNCTION, receive);
    curl_easy_setopt(curl, CURLOPT_WRITEDATA, &body);
    const auto result = curl_easy_perform(curl);
    curl_easy_cleanup(curl);
    curl_global_cleanup();
    if (result != CURLE_OK) {
        std::cerr << curl_easy_strerror(result) << '\n';
        return 1;
    }
    boost::algorithm::trim(body);
    std::cout << body << '\n';
}
