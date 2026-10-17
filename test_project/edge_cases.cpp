namespace Engine {
    class Physics {
    public:
        void Initialize() {
            SetupWorld();
        }
        void SetupWorld() {}
    };
}

int main() {
    
    Engine::Physics p;
    p.Initialize();
    return 0;
}