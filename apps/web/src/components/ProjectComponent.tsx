import React from "react";
import MyContentCompound from "../ui/MyContentCompound";

function ProjectComponent({ content }) {

    const maxCompounds = content.length;

    return (
        <ol className="relative border-s border-gray-500">                  
            {content.map( (compound, index) => <MyContentCompound key={index} {...{index, maxCompounds, compound}} />)}
        </ol>
    );
}

export default ProjectComponent;