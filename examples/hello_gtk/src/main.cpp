#include <gtk/gtk.h>

#include <iostream>
#include <string_view>

static void activate(GtkApplication* app, gpointer) {
    GtkWidget* window = gtk_application_window_new(app);
    gtk_window_set_title(GTK_WINDOW(window), "CLIDE + GTK");
    gtk_window_set_default_size(GTK_WINDOW(window), 320, 120);
    gtk_window_set_child(GTK_WINDOW(window), gtk_label_new("Hello, world!"));
    gtk_window_present(GTK_WINDOW(window));
}

int main(int argc, char** argv) {
    if (argc > 1 && std::string_view(argv[1]) == "--smoke-test") {
        std::cout << "GTK " << gtk_get_major_version() << '.' << gtk_get_minor_version() << '\n';
        return 0;
    }
    GtkApplication* app = gtk_application_new(
        "org.clide.HelloGtk", static_cast<GApplicationFlags>(0));
    g_signal_connect(app, "activate", G_CALLBACK(activate), nullptr);
    const int status = g_application_run(G_APPLICATION(app), argc, argv);
    g_object_unref(app);
    return status;
}
