extern "C" int project_version();

int main() { return project_version() > 0 ? 0 : 1; }
