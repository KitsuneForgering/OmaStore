#include "qtworkarounds.h"

#include <QQmlComponent>
#include <QQmlEngine>
#include <QQuickWindow>
#include <QtTest>

#include <memory>

namespace {
const char *const nodeThreshold = "QSG_RENDERER_BATCH_NODE_THRESHOLD";
const char *const vertexThreshold = "QSG_RENDERER_BATCH_VERTEX_THRESHOLD";
} // namespace

class TestQtWorkarounds : public QObject {
    Q_OBJECT

private slots:
    void init()
    {
        qunsetenv(nodeThreshold);
        qunsetenv(vertexThreshold);
    }

    void otherVersionsAreLeftAlone()
    {
        QtWorkarounds::apply(QStringLiteral("6.12.1"));
        QtWorkarounds::apply(QStringLiteral("6.11.0"));
        QVERIFY(!qEnvironmentVariableIsSet(nodeThreshold));
        QVERIFY(!qEnvironmentVariableIsSet(vertexThreshold));
    }

    // The user's own value stays, for this process and for the programs it
    // starts; what apply() added does not reach them.
    void childrenDoNotInheritTheWorkaround()
    {
        qputenv(vertexThreshold, "2048");
        QtWorkarounds::apply(QStringLiteral("6.12.0"));
        QCOMPARE(qgetenv(nodeThreshold), QByteArray("2147483647"));
        QCOMPARE(qgetenv(vertexThreshold), QByteArray("2048"));
        const QProcessEnvironment env = QtWorkarounds::childEnvironment();
        QVERIFY(!env.contains(QString::fromLatin1(nodeThreshold)));
        QCOMPARE(env.value(QString::fromLatin1(vertexThreshold)), QStringLiteral("2048"));
    }

    // Issue #25: updating a Text with more than 64 glyph nodes (one per color
    // here) segfaulted Qt 6.12.0. The scenario of Qt's own test for
    // QTBUG-151670.
    void relayingOutATextWithManyNodesDoesNotCrash()
    {
        QtWorkarounds::apply();
        QQmlEngine engine;
        QQmlComponent component(&engine);
        component.setData(R"(
            import QtQuick
            Window {
                width: 900; height: 700; visible: true
                property int step: 0
                function runs(n) {
                    let s = ""
                    for (let i = 0; i < 100; ++i)
                        s += "<font color='" + Qt.hsla(i / 100, 1, 0.4, 1) + "'>" + (i + n) % 10 + "</font>"
                    return s
                }
                Item {
                    anchors.fill: parent; clip: true
                    Text { width: parent.width; textFormat: Text.StyledText; opacity: 0.5; text: runs(step) }
                }
            }
        )", QUrl());
        std::unique_ptr<QObject> root(component.create());
        QVERIFY2(root, qPrintable(component.errorString()));
        auto *window = qobject_cast<QQuickWindow *>(root.get());
        QVERIFY(window);
        QVERIFY(QTest::qWaitForWindowExposed(window));
        // The software renderer would pass without testing anything.
        QCOMPARE(window->rendererInterface()->graphicsApi(), QSGRendererInterface::Null);
        for (int step = 1; step <= 4; ++step) {
            window->setProperty("step", step);
            window->grabWindow();
        }
    }
};

QTEST_MAIN(TestQtWorkarounds)
#include "tst_qtworkarounds.moc"
