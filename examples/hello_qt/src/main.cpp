#include <QApplication>
#include <QLabel>

#include <iostream>
#include <string_view>

int main(int argc, char** argv) {
    const bool smoke_test = argc > 1 && std::string_view(argv[1]) == "--smoke-test";
    QApplication app(argc, argv);
    QLabel greeting("Hello, world!");
    greeting.setWindowTitle("CLIDE + Qt");
    greeting.setAlignment(Qt::AlignCenter);
    greeting.resize(320, 120);
    greeting.show();
    if (smoke_test) {
        app.processEvents();
        std::cout << greeting.text().toStdString() << '\n';
        return 0;
    }
    return app.exec();
}
