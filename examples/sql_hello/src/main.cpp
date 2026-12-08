#include <iostream>

#include <rapidjson/stringbuffer.h>
#include <rapidjson/writer.h>
#include <sqlite3.h>

int main() {
    sqlite3* db = nullptr;
    sqlite3_stmt* stmt = nullptr;
    if (sqlite3_open(":memory:", &db) != SQLITE_OK ||
        sqlite3_prepare_v2(db, "SELECT 'Hello from SQLite!'", -1, &stmt, nullptr) != SQLITE_OK ||
        sqlite3_step(stmt) != SQLITE_ROW) {
        std::cerr << (db ? sqlite3_errmsg(db) : "Could not open SQLite") << '\n';
        sqlite3_finalize(stmt);
        sqlite3_close(db);
        return 1;
    }

    rapidjson::StringBuffer buffer;
    rapidjson::Writer<rapidjson::StringBuffer> json(buffer);
    json.StartObject();
    json.Key("message");
    json.String(reinterpret_cast<const char*>(sqlite3_column_text(stmt, 0)));
    json.EndObject();
    std::cout << buffer.GetString() << '\n';

    sqlite3_finalize(stmt);
    sqlite3_close(db);
}
