
import MyContentCompound from "../ui/MyContentCompound";

function ExperienceComponent({ content, searchEmb }) {

    if (!content) {
        console.log("content is undefined or null", content);
        return;
    }
    
    const maxCompounds = content?.length;

    console.log("ExperienceComponent content", content);

    return (
        <ol className="relative border-s border-gray-500">  
            {content.map((compound, index) => {
                return <MyContentCompound key={index} {...{index, maxCompounds, compound, searchEmb}} />
            })}                
        </ol>
    );
}

export default ExperienceComponent;