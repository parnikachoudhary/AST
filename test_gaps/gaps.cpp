#include <vector>

int helper() { return 1; }

template <typename T>
T add(T a, T b) { return a + b; }

int* makePtr() { return nullptr; }
int& getRef() { static int x = 0; return x; }

void log(int) {}
void log(double) {}

namespace Engine {
    class Physics {
    public:
        Physics() : x(helper()) {}
        ~Physics() {}
        void Run();
        bool operator==(const Physics& o) const { return x == o.x; }
    private:
        int x;
    };

    void Physics::Run() {
        add<int>(1, 2);
        log(3);
        auto f = [] { helper(); };
        f();
    }
}

int main() {
    Engine::Physics p;
    p.Run();
    makePtr();
    getRef();
    return 0;
}