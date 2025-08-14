interface User {
    id: number;
    username: string;
    roles: string[];
}

let _user: User | null = null;

export const authService = {
    isLoggedIn: false,
    login(user: User) {
        this.isLoggedIn = true;
        _user = user;
    },
    logout() {
        this.isLoggedIn = false;
        _user = null;
    },
    getUsername() {
        return _user?.username;
    },
    getRoles() {
        return _user?.roles;
    }
};
