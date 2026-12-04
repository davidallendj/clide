#include <iostream>

#include <rapidjson/stringbuffer.h>
#include <rapidjson/writer.h>
#include <sqlite3.h>

int main() {
    sqlite3* db = nullptr;
    if (sqlite3_open(":memory:", &db) != SQLITE_OK) {
        std::cerr << "Could not open SQLite database\n";
        sqlite3_close(db);
        return 1;
    }

    sqlite3_stmt* stmt = nullptr;
    if (sqlite3_prepare_v2(db, "SELECT 'Hello, world!'", -1, &stmt, nullptr) != SQLITE_OK ||
        sqlite3_step(stmt) != SQLITE_ROW) {
        std::cerr << sqlite3_errmsg(db) << '\n';
        sqlite3_finalize(stmt);
        sqlite3_close(db);
        return 1;
    }

    rapidjson::StringBuffer json;
    rapidjson::Writer<rapidjson::StringBuffer> writer(json);
    writer.StartObject();
    writer.Key("message");
    writer.String(reinterpret_cast<const char*>(sqlite3_column_text(stmt, 0)));
    writer.EndObject();
    std::cout << json.GetString() << '\n';

    sqlite3_finalize(stmt);
    sqlite3_close(db);
}
