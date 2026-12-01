#include "qtworkarounds.h"

#include <QByteArrayList>

#include <limits>

namespace {
QByteArrayList &added()
{
    static QByteArrayList names;
    return names;
}
} // namespace

void QtWorkarounds::apply(const QString &qtVersion)
{
    if (qtVersion != QLatin1String("6.12.0"))
        return;
    // Both are needed: past the node threshold alone, Qt still counts vertices.
    for (const char *name : {"QSG_RENDERER_BATCH_NODE_THRESHOLD", "QSG_RENDERER_BATCH_VERTEX_THRESHOLD"}) {
        if (qEnvironmentVariableIsSet(name))
            continue;
        qputenv(name, QByteArray::number(std::numeric_limits<int>::max()));
        added().append(name);
    }
}

QProcessEnvironment QtWorkarounds::childEnvironment()
{
    QProcessEnvironment env = QProcessEnvironment::systemEnvironment();
    for (const QByteArray &name : std::as_const(added()))
        env.remove(QString::fromLatin1(name));
    return env;
}
