import ProfileComponent from "../components/ProfileComponent";

function HomePage() {
    return (
    <>
        <div className="grid grid-cols-12">
            <div className="col-start-1 col-end-13">
                <ProfileComponent />
            </div>
            <div className="col-start-1 col-end-13">
                <h1>Home page</h1>
            </div>
        </div>
    </>
    );
}

export default HomePage;