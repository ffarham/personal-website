

function ProfileComponent() {
    return (
    <>
        <div className="flex flex-col items-center gap-y-4">
            <img
                src="/src/assets/profile.png"
                className="w-48 h-48 rounded-full border-2 border-gray-300 shadow-sm"
                alt="Profile image"
            />
            <div className="flex flex-col items-center gap-y-2">
                <span className="text-lg md:text-xl">Farham Ahmad</span>
                <p className="text-xs md:text-md lg:text-lg text-center">A software engineer who enjoys problem solving. </p>
                <div className="flex flex-row gap-x-2 md:gap-x-4 text-xs md:text-md lg:text-lg">
                    {/* TODO: change to github and linkedin icons */}
                    <a
                        href="https://github.com/ffarham"
                        target="_blank"
                        rel="noopener noreferrer"
                    >
                        GitHub
                    </a>
                    <p>-</p>
                    <a
                        href="https://www.linkedin.com/in/farham-ahmad-419078205/"
                        target="_blank"
                        rel="noopener noreferrer"
                    >
                        LinkedIn
                    </a>
                </div>
            </div>
        </div>
    </> 
    );
}

export default ProfileComponent;