

function ProfileComponent() {
    return (
    <>
        <div className="flex flex-col items-center gap-y-4">
            <img
                src="/src/assets/profile.png"
                className="w-48 h-48 rounded-full"
                alt="Profile image"
            />
            <span className="text-xl md:text-2xl">Farham Ahmad</span>
        </div>
    </> 
    );
}

export default ProfileComponent;